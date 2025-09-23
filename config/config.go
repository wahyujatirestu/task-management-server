package config

import (
	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"

	"errors"
	"os"
	"time"
)

type DBConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	DBName   string
	Driver   string
}

type ApiConfig struct {
	ApiPort string
}

type TokenConfig struct {
	AppName 		 string
	JWTSignatureKey  []byte
	JWTSigningMethod *jwt.SigningMethodHMAC
	AccessTokenTTL   time.Duration
}

type EmailConfig struct {
	SendgridAPIKey string
	EmailSender    string
	EmailSenderName string
	AppBaseURL     string
}

type OAuthConfig struct {
    GitHubClientID     string
    GitHubClientSecret string
    GitHubRedirectURL  string
	FrontendURL        string
	GoogleClientID     string
    GoogleClientSecret string
    GoogleRedirectURL  string
}

type Config struct {
	DBConfig
	ApiConfig
	TokenConfig
	EmailConfig
	OAuthConfig
}

func (c *Config) ReadConfig() error {
	_ = godotenv.Load()

	c.DBConfig = DBConfig{
		Host: 		os.Getenv("DB_HOST"),
		Port: 		os.Getenv("DB_PORT"),
		Username: 	os.Getenv("DB_USERNAME"),
		Password: 	os.Getenv("DB_PASSWORD"),
		DBName: 	os.Getenv("DB_NAME"),
		Driver: 	os.Getenv("DB_DRIVER"),
	}

	c.ApiConfig = ApiConfig{
		ApiPort: 	os.Getenv("API_PORT"),
	}

	c.EmailConfig = EmailConfig{
		SendgridAPIKey: os.Getenv("SENDGRID_API_KEY"),
		EmailSender:    os.Getenv("EMAIL_SENDER"),
		EmailSenderName: os.Getenv("EMAIL_SENDER_NAME"),
		AppBaseURL:      os.Getenv("APP_BASE_URL"),
	}

	c.OAuthConfig = OAuthConfig{
        GitHubClientID:     os.Getenv("GITHUB_CLIENT_ID"),
        GitHubClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
        GitHubRedirectURL:  os.Getenv("GITHUB_REDIRECT_URL"),
		FrontendURL: 		os.Getenv("FRONTEND_URL"),

		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
        GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
        GoogleRedirectURL:  os.Getenv("GOOGLE_REDIRECT_URL"),
    }

	if c.SendgridAPIKey == "" || c.EmailSender == "" {
		return errors.New("Email config is empty")
	}

	accessTokenLifetime := time.Duration(10) * time.Minute

	c.TokenConfig = TokenConfig{
		AppName: 				"Djatify - Task Management",
		JWTSignatureKey: 		[]byte(os.Getenv("ACCESS_TOKEN")),
		JWTSigningMethod: 		jwt.SigningMethodHS256,
		AccessTokenTTL: 		accessTokenLifetime,
	}

	if c.Host == "" || c.Port == "" || c.Username == "" || c.Password == "" || c.DBName == "" {
		return  errors.New("Some config is empty")
	}

	return nil
}

func NewConfig() (*Config, error) {
	config := &Config{}

	if err := config.ReadConfig(); err != nil {
		return nil, err
	}

	return config, nil
}