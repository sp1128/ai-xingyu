package application

import (
	"testing"
	"time"

	"github.com/dujiao-next/internal/config"

	"github.com/golang-jwt/jwt/v5"
)

func testXingyuPeerConfig() config.XingyuAuthConfig {
	// 本站视角：验主商城（peer）签的票
	return config.XingyuAuthConfig{
		Enabled: true, Secret: "test-secret",
		Issuer: "ai.xingyu350.com", PeerIssuer: "xingyu350.com",
		Audience: "ai.xingyu350.com", PeerAudience: "xingyu350.com",
	}
}

func signAsPeer(t *testing.T, c config.XingyuAuthConfig, email string, uid uint, exp time.Time) string {
	t.Helper()
	claims := xingyuTicketClaims{
		Email: email, UID: uid, Nonce: "nonce-1",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: c.PeerIssuer, Audience: jwt.ClaimStrings{c.Audience},
			IssuedAt: jwt.NewNumericDate(time.Now()), ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(c.Secret))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestParseXingyuTicketValid(t *testing.T) {
	c := testXingyuPeerConfig()
	ticket := signAsPeer(t, c, "User@Example.com", 42, time.Now().Add(time.Minute))
	claims, err := parseXingyuTicket(c, ticket)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UID != 42 || claims.Email != "user@example.com" {
		t.Fatalf("unexpected claims %+v", claims)
	}
}

func TestParseXingyuTicketRejects(t *testing.T) {
	c := testXingyuPeerConfig()
	expired := signAsPeer(t, c, "a@b.com", 1, time.Now().Add(-time.Minute))
	if _, err := parseXingyuTicket(c, expired); err == nil {
		t.Fatal("expired ticket accepted")
	}
	good := signAsPeer(t, c, "a@b.com", 1, time.Now().Add(time.Minute))
	wrong := c
	wrong.Secret = "other"
	if _, err := parseXingyuTicket(wrong, good); err == nil {
		t.Fatal("wrong secret accepted")
	}
	wrongAud := c
	wrongAud.Audience = "xingyu350.com"
	if _, err := parseXingyuTicket(wrongAud, good); err == nil {
		t.Fatal("wrong audience accepted")
	}
	longLived := signAsPeer(t, c, "a@b.com", 1, time.Now().Add(time.Hour))
	if _, err := parseXingyuTicket(c, longLived); err == nil {
		t.Fatal("long-lived ticket accepted")
	}
	if _, err := parseXingyuTicket(c, good+"x"); err == nil {
		t.Fatal("tampered ticket accepted")
	}
}

func TestSignXingyuTicketRoundTripAsPeer(t *testing.T) {
	// 本站签票 → 以主商城视角（iss/aud 互换）验票
	c := testXingyuPeerConfig()
	ticket, err := signXingyuTicket(c, "a@b.com", 7, 42, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	peerView := config.XingyuAuthConfig{
		Enabled: true, Secret: c.Secret,
		Issuer: "xingyu350.com", PeerIssuer: "ai.xingyu350.com",
		Audience: "xingyu350.com", PeerAudience: "ai.xingyu350.com",
	}
	claims, err := parseXingyuTicket(peerView, ticket)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UID != 7 || claims.Nonce == "" {
		t.Fatalf("unexpected claims %+v", claims)
	}
}
