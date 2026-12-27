package cli

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/presentation"
	"github.com/ramjac/parchment/internal/printing"
)

func addPresentationCommands(root *cobra.Command, streams output) {
	group := &cobra.Command{
		Use: "presentation", Aliases: []string{"pres"},
		Short: "Create and manage Markdown slide presentations",
	}
	root.AddCommand(groupCommand(group))

	create := &cobra.Command{
		Use: "create <file>", Short: "Create a presentation file", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, service, err := openPresentations(cmd)
			if err != nil {
				return err
			}
			source, err := readPresentationSource(cmd)
			if err != nil {
				return err
			}
			templateFont := ""
			var templateDeck *presentation.Presentation
			if templateChanged(cmd) {
				if cmd.Flags().Changed("body-file") {
					return fmt.Errorf("--template cannot be combined with --body-file")
				}
				templatePath, err := resolveTemplate(cmd, args[0])
				if err != nil {
					return err
				}
				if deck, err := service.Get(cmd.Context(), templatePath); err == nil {
					templateDeck = &deck
					source, templateFont = deck.Source, deck.Font
				} else if isPlainTemplate(err) {
					raw, err := readTemplateRaw(cmd, templatePath)
					if err != nil {
						return err
					}
					if strings.TrimSpace(raw) == "" {
						return fmt.Errorf("--template %q is empty", templatePath)
					}
					source = raw
				} else {
					return err
				}
			}
			path, err := filepath.Abs(args[0])
			if err != nil {
				return err
			}
			var item presentation.Presentation
			if templateDeck != nil {
				item, err = service.CreateFrom(cmd.Context(), path, *templateDeck)
			} else {
				item, err = service.Create(cmd.Context(), path, source)
			}
			if err != nil {
				return err
			}
			drainWarnings(repo, output{err: cmd.ErrOrStderr()})
			if cmd.Flags().Changed("font") {
				font, _ := cmd.Flags().GetString("font")
				item, err = service.SetFont(cmd.Context(), item.Path, font)
				if err != nil {
					return err
				}
			} else if templateFont != "" {
				item, err = service.SetFont(cmd.Context(), item.Path, templateFont)
				if err != nil {
					return err
				}
			}
			return finishCreate(cmd, streams, item.Path, artifact.PresentationKind)
		},
	}
	create.Flags().String("body-file", "", "read Markdown presentation source from a file (- for standard input)")
	create.Flags().String("font", "", "font family: courier, helvetica, or times")
	addTemplateFlag(create)
	addEditFlag(create)
	group.AddCommand(create)

	layout := &cobra.Command{
		Use: "layout <file>", Short: "Change presentation layout", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, service, err := openPresentations(cmd)
			if err != nil {
				return err
			}
			if !cmd.Flags().Changed("font") {
				item, err := service.Get(cmd.Context(), args[0])
				if err != nil {
					return err
				}
				font := item.Font
				if font == "" {
					font = "courier"
				}
				_, err = fmt.Fprintf(streams.out, "font: %s\n", font)
				return err
			}
			font, _ := cmd.Flags().GetString("font")
			if _, err := service.SetFont(cmd.Context(), args[0], font); err != nil {
				return err
			}
			return nil
		},
	}
	layout.Flags().String("font", "", "font family: courier, helvetica, or times")
	group.AddCommand(layout)

	group.AddCommand(&cobra.Command{
		Use: "show <file>", Short: "Show the editable Markdown source", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, service, err := openPresentations(cmd)
			if err != nil {
				return err
			}
			item, err := service.Get(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			_, err = io.WriteString(streams.out, item.Source)
			return err
		},
	})

	group.AddCommand(&cobra.Command{
		Use: "preview <file>", Short: "Print slide-by-slide plain-text preview", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, service, err := openPresentations(cmd)
			if err != nil {
				return err
			}
			item, err := service.Get(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			deck, err := presentation.Parse(item.Source)
			if err != nil {
				return err
			}
			deck.Header, _ = printing.ExpandEmbeddedReferences(deck.Header, item.Workbook)
			for index := range deck.Slides {
				deck.Slides[index].Body, _ = printing.ExpandEmbeddedReferences(deck.Slides[index].Body, item.Workbook)
			}
			_, err = io.WriteString(streams.out, presentation.Preview(deck))
			return err
		},
	})

	group.AddCommand(newPrintCmd(artifact.PresentationKind, streams))

	edit := &cobra.Command{
		Use: "edit <file>", Short: "Replace a presentation's Markdown source", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !cmd.Flags().Changed("body-file") {
				return errors.New("edit requires --body-file")
			}
			repo, service, err := openPresentations(cmd)
			if err != nil {
				return err
			}
			current, err := service.Get(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			source, err := readPresentationSource(cmd)
			if err != nil {
				return err
			}
			_, err = service.Update(cmd.Context(), current, source)
			if err == nil {
				drainWarnings(repo, output{err: cmd.ErrOrStderr()})
			}
			return err
		},
	}
	edit.Flags().String("body-file", "", "read replacement Markdown source from a file (- for standard input)")
	group.AddCommand(edit)

	group.AddCommand(
		newPresentationImageCmd(streams),
		newPresentationImagesCmd(streams),
		newPresentationImageExtractCmd(),
		newPresentationImageRemoveCmd(),
	)

}

func readPresentationSource(cmd *cobra.Command) (string, error) {
	path, _ := cmd.Flags().GetString("body-file")
	if path == "" {
		return "", nil
	}
	data, err := readLimitedInput(cmd, path, "presentation source")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func newPresentationImageCmd(streams output) *cobra.Command {
	cmd := &cobra.Command{
		Use: "image <file> <image-file>", Short: "Embed a PNG, JPEG, or GIF image at the end of a presentation", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, service, err := openPresentations(cmd)
			if err != nil {
				return err
			}
			data, err := os.ReadFile(args[1])
			if err != nil {
				return err
			}
			alt, _ := cmd.Flags().GetString("alt")
			_, name, err := service.AddImage(cmd.Context(), args[0], alt, data)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(streams.out, "%s\n", name)
			return err
		},
	}
	cmd.Flags().String("alt", "", "alternative text for the image")
	return cmd
}

func newPresentationImagesCmd(streams output) *cobra.Command {
	return &cobra.Command{
		Use: "images <file>", Short: "List embedded images", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, service, err := openPresentations(cmd)
			if err != nil {
				return err
			}
			item, err := service.Get(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			for _, img := range item.Images {
				// To compute dimensions, we can use image.DecodeConfig
				conf, format, err := image.DecodeConfig(bytes.NewReader(img.Data))
				if err != nil {
					continue
				}
				fmt.Fprintf(streams.out, "%s\t%s\t%dx%d\t%d bytes\n", img.Name, format, conf.Width, conf.Height, len(img.Data))
			}
			return nil
		},
	}
}

func newPresentationImageExtractCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "image-extract <file> <image-name>", Short: "Extract an embedded image", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, service, err := openPresentations(cmd)
			if err != nil {
				return err
			}
			img, err := service.GetImage(cmd.Context(), args[0], args[1])
			if err != nil {
				return err
			}
			outPath, _ := cmd.Flags().GetString("output")
			if outPath == "" {
				return errors.New("image extraction requires an output file (-o/--output)")
			}
			flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
			if force, _ := cmd.Flags().GetBool("force"); !force {
				flags |= os.O_EXCL
			}
			f, err := os.OpenFile(outPath, flags, 0600)
			if err != nil {
				if os.IsExist(err) {
					return fmt.Errorf("file %q already exists (use --force to overwrite)", outPath)
				}
				return err
			}
			if _, err := f.Write(img.Data); err != nil {
				f.Close()
				return err
			}
			return f.Close()
		},
	}
	cmd.Flags().StringP("output", "o", "", "output file (required)")
	cmd.Flags().Bool("force", false, "overwrite output file if it exists")
	return cmd
}

func newPresentationImageRemoveCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "image-remove <file> <image-name>", Short: "Remove an embedded image from a presentation", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, service, err := openPresentations(cmd)
			if err != nil {
				return err
			}
			strip, _ := cmd.Flags().GetBool("strip-references")
			_, err = service.RemoveImage(cmd.Context(), args[0], args[1], strip)
			return err
		},
	}
	cmd.Flags().Bool("strip-references", false, "remove Markdown image tags referencing the image from the presentation source")
	return cmd
}
