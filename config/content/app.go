package content

type Config struct {
	Path    Paths
	DirPath DirPaths
}

type Paths struct {
	SocketRequest string
}

type DirPaths struct {
	Runtime string
	Config  string
	Share   string
	Cache   string
}
