/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	cmdHelper "barbtils/internal/cmdHelper"
	l "barbtils/internal/logger"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var workDirPath, gitDirPath string

// syncCmd represents the sync command
var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	PreRunE: func(cmd *cobra.Command, args []string) error {
		return confirmArch()
	},
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("sync called")
	},
}

// dotfilesCmd represents the dotfiles command
var dotfilesCmd = &cobra.Command{
	Use:   "dotfiles",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	PreRunE: func(cmd *cobra.Command, args []string) error {
		gitDirPath = os.ExpandEnv(viper.GetString("sync.dotfiles.gitDir"))
		workDirPath = os.ExpandEnv(viper.GetString("sync.dotfiles.workDir"))
		return confirmArch()
	},
	Run: func(cmd *cobra.Command, args []string) {
		runGitOnDotfiles()
	},
}

func getOSName() string {
	shit := *exec.Command(
		"sh",
		"-c", "hostnamectl status --json short | jq -r '.OperatingSystemPrettyName'")
	output, err := shit.Output()
	if err != nil {
		panic(err)
	}
	return strings.TrimSpace(string(output))
}

func confirmArch() error {
	if getOSName() != "Arch Linux" {
		return errors.New("None of these commands will work for you unless you're on Arch Linux (due to pacman)")
	}
	return nil
}

func helperNameAUR() string {
	aurHelpers := []string{"yay", "paru"}
	var existingHelper string = ""

	for _, v := range aurHelpers {
		out, err := exec.LookPath(v)
		if err != nil {
			err.Error()
		}
		existingHelper = out
	}
	if existingHelper == "" {
		panic("oh man, no AUR helper found, go install paru or yay first")
	}

	return strings.TrimSpace(existingHelper)
}

func getInstalledPkgs() []string {
	c := exec.Command(helperNameAUR(), "-Qeq")

	o, err := c.Output()
	if err != nil {
		panic(err)
	}

	var alteredArr []string
	arr := strings.Split(strings.TrimSpace(string(o)), "\n")
	for _, v := range arr {
		s, found := strings.CutSuffix(v, "-bin")
		if !found {
			alteredArr = append(alteredArr, strings.TrimSpace(v))
		} else {
			alteredArr = append(alteredArr, strings.TrimSpace(s))
		}
	}

	return alteredArr
}

func findInstalledPkgsInConfig() []string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		panic(err)
	}

	parseArgs := getInstalledPkgs()

	parseArgs = append(parseArgs, "-maxdepth", "1", "-maxdepth", "0", "-type", "d")
	oof := exec.Cmd{
		Path: "/usr/bin/find",
		Args: parseArgs,
		Dir:  configDir,
	}

	output, err := oof.Output()
	if err != nil {
		fmt.Errorf("errr in dir command: %v", err).Error()
	}
	return strings.Split(strings.TrimSpace(string(output)), "\n")
}

func runGitOnDotfiles() {

	l.Debug("[runGitOnDotfiles]", "workDirPath", workDirPath)
	l.Debugf("gitDirPath: %v\n", gitDirPath)

	dirs := strings.Join(findInstalledPkgsInConfig(), " $HOME/.config/")
	dirs = "$HOME/.config/" + dirs

	l.Logger.Debugf("dirs: %v\n", dirs)

	runGitCmdOnDotfiles(gitDirPath, workDirPath, "ls-files --error-unmatch "+dirs)
}

func runGitCmdOnDotfiles(gitDir, workDir, cmd string) {
	compose := fmt.Sprintf("--git-dir=%s --work-tree=%s ", gitDir, workDir)
	_, err := cmdHelper.ExecCommandWithError("git", compose, cmd)
	if err != "" {
		l.Logger.Debug("[Sync Dotfiles]", "error", err)
		parseGitLsFilesError(err)
	}
	l.Logger.Debug("[Results]", "for", gitDir)
}

func parseGitLsFilesError(err string) {
	fmt.Printf("%v\n", err)
}

func init() {
	RootCmd.AddCommand(syncCmd)
	syncCmd.AddCommand(dotfilesCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// syncCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// syncCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

// type ConventionType struct {
// 	Rc         string
// 	XDG        string
// 	ConfigHome string
// }
//
// func filterConventions(s string) (ConventionType, string) {
// 	configDir, _ := os.UserConfigDir()
//
// 	switch s {
// 	case "~/.config" + s:
// 		return ConventionType.ConfigHome, ""
// 	case "." + s + "rc":
// 		return
// 	case configDir + "/" + s:
// 		return
// 	default:
// 		return
// 	}
// }
