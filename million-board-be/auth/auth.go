package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"million_board/config"
	"million_board/services"
	"million_board/types"
	"strings"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"
)

var playerFlipFlop atomic.Uint32

// address is where the request comes from, "" if unknown
func RegisterPlayer(name string, password string, address string) (string, types.Player, error) {
	if !validName(name) {
		return "", types.Player{}, fmt.Errorf("الاسم يجب ألا يتجاوز %d حرفاً", maxNameLength)
	}

	exists, err := services.Mongo.CheckPlayer(name)
	if err != nil {
		log.Printf("Failed to look up player %q: %v", name, err)
		return "", types.Player{}, errors.New("فشل الوصول لسجل اللاعبين")
	}
	if exists {
		return "", types.Player{}, fmt.Errorf("هذا الاسم (%q) مسجل مسبقاً", name)
	}

	if address != "" && !registrations.take(address) {
		return "", types.Player{}, ErrTooManyAttempts
	}
	passwordHash, err := hashPassword(password)
	if err != nil {
		log.Printf("Failed to hash a password: %v", err)
		return "", types.Player{}, errors.New("فشل في تسجيل اللاعب")
	}

	// Atomic flip-flop for team assignment
	isRed := playerFlipFlop.Add(1)%2 == 0
	team := "blue"
	if isRed {
		team = "red"
	}

	log.Printf("Assigning player %q to team %q", name, team)

	newPlayer := types.Player{
		Name:         name,
		Team:         team,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now().UnixMilli(),
	}

	err = services.Mongo.AddNewPlayer(&newPlayer)
	if errors.Is(err, services.ErrNameTaken) {
		return "", types.Player{}, fmt.Errorf("هذا الاسم (%q) مسجل مسبقاً", name)
	}
	if err != nil {
		log.Printf("Failed to register player %q: %v", name, err)
		return "", types.Player{}, errors.New("فشل في تسجيل اللاعب")
	}

	arTeam := "الأزرق"
	if isRed {
		arTeam = "الأحمر"
	}

	services.PROM.RecordRegister()
	return fmt.Sprintf("تم تسجيل اللاعب %q بنجاح في الفريق %s", name, arTeam), newPlayer, nil
}

func LoginPlayer(name string, password string, address string) (types.Token, error) {
	player, err := services.Mongo.GetPlayer(name)
	if err != nil {
		return types.Token{}, fmt.Errorf("حساب اللاعب %q غير موجود", name)
	}

	// counted before checking, so that parallel guesses are counted too
	attemptKey := name + "\x00" + address
	if !failedLogins.take(attemptKey) {
		return types.Token{}, ErrTooManyAttempts
	}
	correct, legacy := checkPassword(player.PasswordHash, password)
	if !correct {
		return types.Token{}, fmt.Errorf("بيانات الدخول غير صحيحة")
	}
	failedLogins.reset(attemptKey)
	if legacy {
		// the player can still login if this fails, the next login tries again
		if err := upgradePassword(player, password); err != nil {
			log.Printf("Failed to upgrade the password hash of player %s: %v", player.ID.Hex(), err)
		}
	}

	tokenString, err := signToken(player)
	if err != nil {
		return types.Token{}, fmt.Errorf("فشل في إنشاء رمز الدخول: %w", err)
	}

	services.PROM.RecordLogin()
	return types.Token{Value: tokenString}, nil
}

const maxNameLength = 32

func validName(name string) bool {
	return utf8.ValidString(name) && utf8.RuneCountInString(name) <= maxNameLength &&
		!strings.ContainsFunc(name, unicode.IsControl)
}

func upgradePassword(player types.Player, password string) error {
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	return services.Mongo.ReplacePasswordHash(player.ID, player.PasswordHash, hash)
}

func signToken(player types.Player) (string, error) {
	issuedAt := time.Now().Unix()
	claims := types.Claims{
		PlayerClaim: types.PlayerClaim{
			ID:        player.ID.Hex(),
			Name:      player.Name,
			CreatedAt: player.CreatedAt,
		},
		IssuedAt: issuedAt,
	}

	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	claimsB64 := base64.StdEncoding.EncodeToString(claimsJSON)
	signature := sign(claimsB64)

	return claimsB64 + "." + signature, nil
}

func VerifyToken(tokenString string) (types.PlayerClaim, error) {
	// const tokenMaxAgeSecs = 86400 // 24 hours
	const tokenMaxAgeSecs = 3600 // 1 hour for demo

	parts := strings.Split(tokenString, ".")
	if len(parts) != 2 {
		return types.PlayerClaim{}, fmt.Errorf("تنسيق رمز الدخول غير صالح")
	}

	claimsB64 := parts[0]
	signature := parts[1]

	if !hmac.Equal([]byte(signature), []byte(sign(claimsB64))) {
		return types.PlayerClaim{}, fmt.Errorf("توقيع رمز الدخول غير صالح")
	}

	claimsJSON, err := base64.StdEncoding.DecodeString(claimsB64)
	if err != nil {
		return types.PlayerClaim{}, fmt.Errorf("فشل في فك رموز رمز الدخول")
	}

	var claims types.Claims
	err = json.Unmarshal(claimsJSON, &claims)
	if err != nil {
		return types.PlayerClaim{}, fmt.Errorf("بيانات رمز الدخول غير صالحة")
	}

	if time.Now().Unix()-claims.IssuedAt > tokenMaxAgeSecs {
		return types.PlayerClaim{}, fmt.Errorf("انتهت جلسة الدخول، يرجى تسجيل الدخول مرة أخرى")
	}

	return claims.PlayerClaim, nil
}

// the secret is read on every call, it isn't loaded yet when this package is initialized
func sign(data string) string {
	mac := hmac.New(sha256.New, []byte(config.JwtSecret))
	mac.Write([]byte(data))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
