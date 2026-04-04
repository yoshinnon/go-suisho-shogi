package lobby

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
)

const (
	colWaitingUsers  = "waiting_users"
	colMatchRequests = "match_requests"
	colGameSessions  = "game_sessions"
	waitingTTL       = 10 * time.Minute
	matchRequestTTL  = 60 * time.Second
)

// Client は Firestore ロビー操作のクライアント
type Client struct {
	fs        *firestore.Client
	projectID string
}

func New(ctx context.Context, projectID string) (*Client, error) {
	fs, err := firestore.NewClient(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("firestore.NewClient: %w", err)
	}
	return &Client{fs: fs, projectID: projectID}, nil
}

func (c *Client) Close() error { return c.fs.Close() }

// ── 待機部屋 ─────────────────────────────────────────────────────────────────

type WaitingUser struct {
	UserID       string    `firestore:"user_id"`
	Nickname     string    `firestore:"nickname"`
	Rating       int       `firestore:"rating"`
	AvatarURL    string    `firestore:"avatar_url"`
	TimeLimitSec int       `firestore:"time_limit_sec"`
	Status       string    `firestore:"status"` // "WAITING" | "MATCHED"
	CreatedAt    time.Time `firestore:"created_at"`
	ExpiresAt    time.Time `firestore:"expires_at"` // TTL: +10分
}

// EnterWaiting は自分を待機リストに登録する
func (c *Client) EnterWaiting(ctx context.Context, userID, nickname, avatarURL string, rating, timeLimitSec int) error {
	now := time.Now()
	doc := &WaitingUser{
		UserID:       userID,
		Nickname:     nickname,
		Rating:       rating,
		AvatarURL:    avatarURL,
		TimeLimitSec: timeLimitSec,
		Status:       "WAITING",
		CreatedAt:    now,
		ExpiresAt:    now.Add(waitingTTL),
	}
	_, err := c.fs.Collection(colWaitingUsers).Doc(userID).Set(ctx, doc)
	if err != nil {
		return fmt.Errorf("EnterWaiting: %w", err)
	}
	slog.Info("user entered waiting room", "userID", userID)
	return nil
}

// LeaveWaiting は自分を待機リストから削除する
func (c *Client) LeaveWaiting(ctx context.Context, userID string) error {
	_, err := c.fs.Collection(colWaitingUsers).Doc(userID).Delete(ctx)
	if err != nil {
		return fmt.Errorf("LeaveWaiting: %w", err)
	}
	slog.Info("user left waiting room", "userID", userID)
	return nil
}

// ListWaiting は待機中ユーザーを created_at 昇順で取得する（最大50件）
func (c *Client) ListWaiting(ctx context.Context) ([]WaitingUser, error) {
	iter := c.fs.Collection(colWaitingUsers).
		Where("status", "==", "WAITING").
		OrderBy("created_at", firestore.Asc).
		Limit(50).
		Documents(ctx)
	defer iter.Stop()

	var users []WaitingUser
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("ListWaiting: %w", err)
		}
		var u WaitingUser
		if err := doc.DataTo(&u); err != nil {
			continue
		}
		users = append(users, u)
	}
	return users, nil
}

// ── マッチング申請 ────────────────────────────────────────────────────────────

type MatchRequest struct {
	RequestID    string    `firestore:"request_id"`
	FromUserID   string    `firestore:"from_user_id"`
	ToUserID     string    `firestore:"to_user_id"`
	FromNickname string    `firestore:"from_nickname"`
	TimeLimitSec int       `firestore:"time_limit_sec"`
	Status       string    `firestore:"status"` // "PENDING" | "ACCEPTED" | "DECLINED" | "EXPIRED"
	CreatedAt    time.Time `firestore:"created_at"`
	ExpiresAt    time.Time `firestore:"expires_at"` // TTL: +60秒
}

// SendMatchRequest は対戦申請を送る
func (c *Client) SendMatchRequest(ctx context.Context, requestID, fromUserID, toUserID, fromNickname string, timeLimitSec int) error {
	now := time.Now()
	doc := &MatchRequest{
		RequestID:    requestID,
		FromUserID:   fromUserID,
		ToUserID:     toUserID,
		FromNickname: fromNickname,
		TimeLimitSec: timeLimitSec,
		Status:       "PENDING",
		CreatedAt:    now,
		ExpiresAt:    now.Add(matchRequestTTL),
	}
	_, err := c.fs.Collection(colMatchRequests).Doc(requestID).Set(ctx, doc)
	if err != nil {
		return fmt.Errorf("SendMatchRequest: %w", err)
	}
	slog.Info("match request sent", "from", fromUserID, "to", toUserID)
	return nil
}

// UpdateMatchRequest は申請のステータスを更新する
func (c *Client) UpdateMatchRequest(ctx context.Context, requestID, status string) error {
	_, err := c.fs.Collection(colMatchRequests).Doc(requestID).Update(ctx, []firestore.Update{
		{Path: "status", Value: status},
	})
	if err != nil {
		return fmt.Errorf("UpdateMatchRequest: %w", err)
	}
	return nil
}

// GetMatchRequest は申請情報を取得する
func (c *Client) GetMatchRequest(ctx context.Context, requestID string) (*MatchRequest, error) {
	doc, err := c.fs.Collection(colMatchRequests).Doc(requestID).Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetMatchRequest: %w", err)
	}
	var req MatchRequest
	if err := doc.DataTo(&req); err != nil {
		return nil, fmt.Errorf("DataTo: %w", err)
	}
	return &req, nil
}

// ── ゲームセッション（Firestore）─────────────────────────────────────────────

type GameSession struct {
	GameID        string    `firestore:"game_id"`
	SenteUID      string    `firestore:"sente_uid"`
	GoteUID       string    `firestore:"gote_uid"`
	CurrentSFEN   string    `firestore:"current_sfen"`
	CurrentTurn   string    `firestore:"current_turn"`
	SenteTimeLeft int64     `firestore:"sente_time_left"`
	GoteTimeLeft  int64     `firestore:"gote_time_left"`
	Status        string    `firestore:"status"` // "PLAYING" | "FINISHED"
	UpdatedAt     time.Time `firestore:"updated_at"`
}

// CreateGameSession は Firestore にゲームセッションを作成する（両者のリアルタイム同期用）
func (c *Client) CreateGameSession(ctx context.Context, gameID, senteUID, goteUID string, timeLimitMS int64) error {
	now := time.Now()
	doc := &GameSession{
		GameID:        gameID,
		SenteUID:      senteUID,
		GoteUID:       goteUID,
		CurrentSFEN:   "lnsgkgsnl/1r5b1/ppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL b - 1",
		CurrentTurn:   "SENTE",
		SenteTimeLeft: timeLimitMS,
		GoteTimeLeft:  timeLimitMS,
		Status:        "PLAYING",
		UpdatedAt:     now,
	}
	_, err := c.fs.Collection(colGameSessions).Doc(gameID).Set(ctx, doc)
	if err != nil {
		return fmt.Errorf("CreateGameSession: %w", err)
	}
	return nil
}

// UpdateGameSession は局面・時計をリアルタイムで更新する
func (c *Client) UpdateGameSession(ctx context.Context, gameID, sfen, turn string, senteTimeLeft, goteTimeLeft int64) error {
	_, err := c.fs.Collection(colGameSessions).Doc(gameID).Update(ctx, []firestore.Update{
		{Path: "current_sfen", Value: sfen},
		{Path: "current_turn", Value: turn},
		{Path: "sente_time_left", Value: senteTimeLeft},
		{Path: "gote_time_left", Value: goteTimeLeft},
		{Path: "updated_at", Value: time.Now()},
	})
	return err
}

// RemoveWaitingBoth は両対局者を待機リストから削除する（マッチング成立時）
func (c *Client) RemoveWaitingBoth(ctx context.Context, userIDA, userIDB string) {
	for _, uid := range []string{userIDA, userIDB} {
		if err := c.LeaveWaiting(ctx, uid); err != nil {
			slog.Warn("LeaveWaiting failed", "uid", uid, "error", err)
		}
	}
}
