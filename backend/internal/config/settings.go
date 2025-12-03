package config

type Settings struct {
	Port string
}

func Load() Settings {
	return Settings{Port: "8080"}
}
