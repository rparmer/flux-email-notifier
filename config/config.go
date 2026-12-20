package config

import (
	"os"
	"strings"

	"github.com/spf13/viper"
)

type config struct {
	Server server
	SMTP   smtp
	From   contact
	To     contact
}

type server struct {
	Port int
}

type smtp struct {
	Address  string
	Port     int
	Username string
	Password string
}

type contact struct {
	Name    string
	Address string
}

var v *viper.Viper
var c *config

func init() {
	v = viper.New()

	// Support for config files
	cp := os.Getenv("FEN_CONFIG_PATH")
	v.SetConfigName("config")
	v.AddConfigPath(cp)
	v.AddConfigPath(".")

	// Support for environment variables
	replacer := strings.NewReplacer(".", "_")
	v.SetEnvKeyReplacer(replacer)
	v.AutomaticEnv()

	// Map environment variables to structs
	v.BindEnv("server.port", "FEN_SERVER_PORT")
	v.BindEnv("smtp.address", "FEN_SMTP_ADDRESS")
	v.BindEnv("smtp.port", "FEN_SMTP_PORT")
	v.BindEnv("smtp.username", "FEN_SMTP_USERNAME")
	v.BindEnv("smtp.password", "FEN_SMTP_PASSWORD")
	v.BindEnv("from.name", "FEN_FROM_NAME")
	v.BindEnv("from.address", "FEN_FROM_ADDRESS")
	v.BindEnv("to.name", "FEN_TO_NAME")
	v.BindEnv("to.address", "FEN_TO_ADDRESS")

	// Configure default values
	v.SetDefault("server.port", 3000)

	v.ReadInConfig()
	v.WatchConfig()
}

func GetConfig() *config {
	v.Unmarshal(&c)
	return c
}
