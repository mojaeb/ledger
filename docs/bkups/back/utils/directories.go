package utils

import (
	"os"
)

// log file path in project root
var logPath string = os.ExpandEnv("logs/application.log")

//func Root() string {
//	////read project root directory
//	//_, filename, _, _ := runtime.Caller(0)
//	//dir := path.Join(path.Dir(filename), "..")
//	//err := os.Chdir(dir)
//	//if err != nil {
//	//	Log("error", err.Error())
//	//}
//	//return dir
//	return ""
//}

func fileExists(filename string) bool {
	info, err := os.Stat(filename)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}
