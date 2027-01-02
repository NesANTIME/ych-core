package model

type Configuration struct {
	WorkDir  WorksDirs
	PathFile PathFiles
	Dev      UrlsDevelopment
	User     User
}

type WorksDirs struct {
	Runtime string
	Config  string
	Share   string
	Cache   string
}

type PathFiles struct {
	Setting           string
	SocketHear        string
	VirtualMachineIso string
}

type UrlsDevelopment struct {
	Repository string
	ISO        string
}

type User struct {
	Setting     Settings
	IPC         IPC
	PrefixIfTap string
}

type IPC struct {
	MaxLimiteConn int
	MaxMsgBytes   int
}
