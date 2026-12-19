package cmd

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/ErdemOzgen/blackdagger/internal/management"
	"github.com/spf13/cobra"
)

func importTemplateCmd() *cobra.Command {
	return &cobra.Command{
		Use:          "import-template FILE EXPECTED_SHA256 WORKSPACE",
		Short:        "Stage a reviewed, offline workflow for the management editor",
		Args:         cobra.ExactArgs(3),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := stageTemplate(args[0], args[1], args[2]); err != nil {
				return errors.New("TEMPLATE_REJECTED")
			}
			cmd.Println("STAGED_FOR_REVIEW")
			return nil
		},
	}
}

func stageTemplate(source, digest, workspace string) error {
	invalid := errors.New("invalid input")
	info, err := os.Lstat(source)
	if err != nil || !info.Mode().IsRegular() || info.Size() > management.MaxBytes {
		return invalid
	}
	file, err := os.Open(source)
	if err != nil {
		return invalid
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, management.MaxBytes+1))
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != digest || management.Validate(string(raw)).Code != "OK" {
		return invalid
	}
	root, err := os.OpenRoot(workspace)
	if err != nil {
		return err
	}
	defer root.Close()
	if err = root.Mkdir("definitions", 0700); err != nil && !os.IsExist(err) {
		return err
	}
	dir, err := root.OpenRoot("definitions")
	if err != nil {
		return err
	}
	defer dir.Close()
	name := ".stage-" + rand.Text()
	tmp, err := dir.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer dir.Remove(name)
	_, err = tmp.Write(raw)
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	// A hard link publishes the complete bytes without replacing existing edits.
	return dir.Link(name, digest+".yaml")
}
