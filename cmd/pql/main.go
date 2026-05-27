// Copyright 2024 RunReveal Inc.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/spf13/cobra"
	"zombiezen.com/go/bass/sigterm"
)

func main() {
	rootCommand := &cobra.Command{
		Use:   "pql [options] [FILE [...]]",
		Short: "Translate Pipeline Query Language into SQL",

		DisableFlagsInUseLine: true,
		SilenceErrors:         true,
		SilenceUsage:          true,
	}
	outputPath := rootCommand.Flags().StringP("output", "o", "", "file to write SQL to (defaults to stdout)")
	rootCommand.RunE = func(cmd *cobra.Command, args []string) (err error) {
		input, err := makeInput(args)
		if err != nil {
			return err
		}
		output, err := makeOutput(*outputPath)
		if err != nil {
			input.Close()
			return err
		}

		err = run(cmd.Context(), output, input, func(err error) {
			fmt.Fprintf(os.Stderr, "pql: %v\n", err)
		})
		if err2 := output.Close(); err == nil {
			err = err2
		}
		input.Close()
		return err
	}

	ctx, cancel := signal.NotifyContext(context.Background(), sigterm.Signals()...)
	err := rootCommand.ExecuteContext(ctx)
	cancel()
	if err != nil {
		fmt.Fprintf(os.Stderr, "pql: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, output io.Writer, input io.Reader, logError func(error)) error {
	_ = "STUB: not implemented"
	return nil
}

// Nudge for usage if running interactively.

// Valid let statements are prepended to an ongoing prelude.

func makeInput(args []string) (io.ReadCloser, error) {
	_ = "STUB: not implemented"
	return *new(io.ReadCloser), nil
}

func makeOutput(arg string) (io.WriteCloser, error) {
	_ = "STUB: not implemented"
	return *new(io.WriteCloser), nil
}

func isTerminal(r io.Reader) bool { _ = "STUB: not implemented"; return false }

// A multiReadCloser is a logical concatenation of its input readers,
// much like [io.MultiReader].
// However, it also implements [io.Closer]
// and closes its inputs as they are finished reading.
type multiReadCloser struct {
	readers []io.ReadCloser
}

func (mrc *multiReadCloser) Read(p []byte) (n int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (mrc *multiReadCloser) Close() error { _ = "STUB: not implemented"; return nil }

type nopReadCloser struct {
	io.Reader
}

func (nopReadCloser) Close() error { _ = "STUB: not implemented"; return nil }

type nopWriteCloser struct {
	io.Writer
}

func (nopWriteCloser) Close() error { _ = "STUB: not implemented"; return nil }
