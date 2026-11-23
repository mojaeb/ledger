package commons

var (
	commit  string
	builtAt string
	builtBy string
	version string
)

func GetCommit() string {
	return commit
}

func GetVersion() string {
	return version
}

func GetBuiltBy() string {
	return builtBy
}
func GetBuiltAt() string {
	return builtAt
}

func SetCommit(c string) {
	commit = c
}

func SetVersion(v string) {
	version = v
}

func SetBuiltBy(bb string) {
	builtBy = bb
}
func SetBuiltAt(ba string) {
	builtAt = ba
}
