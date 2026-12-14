package structure

type Settings struct {
	Application Application `toml:"application"`
}

type Application struct {
	Language string `toml:"language"`
}
