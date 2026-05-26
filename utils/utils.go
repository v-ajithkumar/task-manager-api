package utils

import (
	"regexp"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"
)

func ValidateEmail(email string) bool {
	emailRegex := `^[a-zA-Z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`

	//compiles the emailRegex provided by developer
	re := regexp.MustCompile(emailRegex)
	//the incoming payload must match these regex
	res := re.MatchString(email)
	return res

}

func HashPasswordGenerate(password string) (string, error) {

	//generate hashed password using random salt values
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return "", err
	}

	return string(hashedPassword), err
}

func CheckPassword(dbPassword string, password string) error {

	return bcrypt.CompareHashAndPassword(
		[]byte(dbPassword),
		[]byte(password),
	)
}

var JwtSecret []byte = []byte("my-password-123")

func GenerateJwtToken(userID int16, role string, email string) (string, error) {

	//header section MapClaims is used to  store JWT payload data as key-value pairs. and convert into json
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
		"iat":     time.Now().Unix(),
	}
	//creates the JWT token object and  choose signing algorithm
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(JwtSecret)

}

func PgtypeText(input string) pgtype.Text {
	res := pgtype.Text{
		String: input,
		Valid:  true,
	}

	return res
}

func PgtypeTimestamp(input string) pgtype.Timestamp {
	parsedTime, _ := time.Parse(
		time.RFC3339,
		input,
	)

	res := pgtype.Timestamp{
		Time:  parsedTime,
		Valid: true,
	}

	return res
}

func StringToInt16(input string) (int16, error) {
	num, err := strconv.ParseInt(input, 10, 16)
	if err != nil {
		return 0, err
	}
	return int16(num), nil
}

func StringToInt32(input string) (int32, error) {
	num, err := strconv.ParseInt(input, 10, 32)
	if err != nil {
		return 0, err
	}
	return int32(num), nil
}

func StringtoPgtypeInt2(input string) (pgtype.Int2, error) {
	num, err := strconv.ParseInt(input, 10, 16)
	if err != nil {
		return pgtype.Int2{}, err
	}
	res := pgtype.Int2{
		Int16: int16(num),
		Valid: true,
	}
	return res, nil
}
