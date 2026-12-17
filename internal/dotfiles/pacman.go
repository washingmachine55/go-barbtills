package dotfiles

import (
	"os/exec"
	"strings"
)

func runCmd(args []string) []string {
	c := exec.Command("pacman", args...)

	o, err := c.Output()
	if err != nil {
		panic(err)
	}

	var alteredArr []string
	arr := strings.Split(strings.TrimSpace(string(o)), "\n")
	for _, v := range arr {
		alteredArr = append(alteredArr, strings.TrimSpace(v))
	}

	return alteredArr
}

func ListExplicitlyInstalledPackages() []string {
	res := runCmd([]string{"-Qeq"})
	return res
}

// c := exec.Command("pacman", "-Ql")
func RetrieveFilesBelongingToPackage(args []string) []string {
	args = append([]string{"-Qlq"}, args...)
	res := runCmd(args)
	var arr []string
	for _, v := range res {
		// split := strings.Split(v, " ")
		arr = append(arr, v)
	}
	return arr
}

func AllFilesBelongingToPackages() map[string][]string {
	// RetrieveFilesBelongingToPackage(ListExplicitlyInstalledPackages())
	//
	var shit map[string][]string = make(map[string][]string)

	for _, v := range ListExplicitlyInstalledPackages() {
		filePaths := RetrieveFilesBelongingToPackage([]string{v})
		shit[v] = filePaths
	}

	return shit
}
