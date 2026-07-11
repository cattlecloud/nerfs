package antispam

type Config struct {
	Model    string `toml:"model"`
	Username string `toml:"username"`
	Password string `toml:"password"`
	Endpoint string `toml:"endpoint"`
}
