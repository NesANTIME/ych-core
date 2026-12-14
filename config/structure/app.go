package structure

type Configure struct {
	WorkDir  WorkDirs
	PathFile PathFiles
	Setting  Settings
}

type WorkDirs struct {
	Runtime string
	Config  string
	Share   string
	Cache   string
}

type PathFiles struct {
	SocketHear string
	Settings   string
}
