package mtproto

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/telegram/peers"
	"github.com/gotd/td/tg"
)

type Userbot struct {
	APIID       int
	APIHash     string
	Phone       string
	Password    string
	SessionPath string
	Voice       *VoiceEngine

	mu        sync.RWMutex
	api       *tg.Client
	peers     *peers.Manager
	ready     chan struct{}
	readyOnce sync.Once
	callMu    sync.Mutex
	calls     map[int64]*tg.InputGroupCall
}

func NewUserbot(apiID int, apiHash, phone, password, sessionPath string, voice *VoiceEngine) *Userbot {
	return &Userbot{
		APIID: apiID, APIHash: apiHash, Phone: phone, Password: password,
		SessionPath: sessionPath, Voice: voice,
		ready: make(chan struct{}), calls: make(map[int64]*tg.InputGroupCall),
	}
}

type UserAuthenticator struct {
	PhoneNumber   string
	PasswordValue string
}

func (a UserAuthenticator) Phone(context.Context) (string, error) {
	return a.PhoneNumber, nil
}

func (a UserAuthenticator) Code(context.Context, *tg.AuthSentCode) (string, error) {
	fmt.Print("Telegram login code: ")
	var code string
	_, err := fmt.Fscan(os.Stdin, &code)
	return code, err
}

func (a UserAuthenticator) Password(context.Context) (string, error) {
	if a.PasswordValue != "" {
		return a.PasswordValue, nil
	}
	fmt.Print("Telegram 2FA password: ")
	var password string
	_, err := fmt.Fscan(os.Stdin, &password)
	return password, err
}

func (a UserAuthenticator) AcceptTermsOfService(context.Context, tg.HelpTermsOfService) error {
	return nil
}

func (a UserAuthenticator) SignUp(context.Context) (auth.UserInfo, error) {
	return auth.UserInfo{}, fmt.Errorf("new account registration is not supported")
}

func (u *Userbot) Run(ctx context.Context) error {
	if u.APIID == 0 || u.APIHash == "" || u.Phone == "" {
		return fmt.Errorf("MTProto credentials are incomplete")
	}
	if err := os.MkdirAll(filepath.Dir(u.SessionPath), 0700); err != nil {
		return err
	}
	storage := &session.FileStorage{Path: u.SessionPath}
	client := telegram.NewClient(u.APIID, u.APIHash, telegram.Options{
		SessionStorage: storage,
	})
	return client.Run(ctx, func(ctx context.Context) error {
		status, err := client.Auth().Status(ctx)
		if err != nil {
			return err
		}
		if !status.Authorized {
			flow := auth.NewFlow(
				UserAuthenticator{PhoneNumber: u.Phone, PasswordValue: u.Password},
				auth.SendCodeOptions{CurrentNumber: true},
			)
			if err := client.Auth().IfNecessary(ctx, flow); err != nil {
				return err
			}
		}
		peerManager := (peers.Options{}).Build(client.API())
		if err := peerManager.Init(ctx); err != nil {
			return fmt.Errorf("initialize Telegram peers: %w", err)
		}
		u.mu.Lock()
		u.api = client.API()
		u.peers = peerManager
		u.mu.Unlock()
		u.readyOnce.Do(func() { close(u.ready) })
		defer func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			if err := u.LeaveAll(shutdownCtx); err != nil {
				slog.Error("leave group video chats during shutdown", "error", err)
			}
			u.mu.Lock()
			u.api = nil
			u.peers = nil
			u.mu.Unlock()
		}()
		<-ctx.Done()
		return nil
	})
}
