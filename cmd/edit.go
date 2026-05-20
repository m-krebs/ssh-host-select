/*
Copyright © 2026 Michael Krebs <michikrbs@gmail.com>
*/
package cmd

import (
	"fmt"
	"log"
	"os"
	"os/exec"

	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
)

// editCmd represents the edit command
var editCmd = &cobra.Command{
	Use:   "edit",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		editor, editorExists := os.LookupEnv("EDITOR")
		if editorExists != true {
			log.Fatal("No editor set")
		}

		log.Printf("Editor is '%v'", editor)
		nvim := exec.Command("code")

		items := []string{"vim", "code"}
		index := -1
		var result string
		var err error

		for index < 0 {
			prompt := promptui.SelectWithAdd{
				Label:    "What's your text editor",
				Items:    items,
				AddLabel: "Other",
			}

			index, result, err = prompt.Run()

			if index == -1 {
				items = append(items, result)
			}
		}

		if err != nil {
			fmt.Printf("Prompt failed %v\n", err)
			return
		}

		fmt.Printf("You choose %s\n", result)

		nvim = exec.Command(string(result))

		nvim.Stdin = os.Stdin
		nvim.Stdout = os.Stdout
		nvim.Stderr = os.Stderr

		nvim.Env = os.Environ()

		if err := nvim.Run(); err != nil {
			panic(err)
		}

		// out, err := exec.Command("nvim").CombinedOutput()
		// if err != nil {
		// 	log.Println("Yo Mama")
		// 	log.Fatal(err)
		// }

		// fmt.Println(string(out))

		fmt.Println("edit called")
	},
}

func init() {
	rootCmd.AddCommand(editCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// editCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// editCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
