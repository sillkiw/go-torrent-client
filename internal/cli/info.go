package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dustin/go-humanize"
	"github.com/sillkiw/go-torrent-client/internal/models"
	"github.com/spf13/cobra"
	"github.com/zeebo/bencode"
)

func NewInfoCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "info [torrent file]",
		Short: "Decode bencoded torrent file and give information about it",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			torrentFileName := args[0]

			path, err := filepath.Abs(torrentFileName)
			if err != nil {
				return fmt.Errorf("error resolving path: %w", err)
			}

			trfd, err := os.Open(path)
			if err != nil {
				return fmt.Errorf("failed to open: %w", err)
			}

			dec := bencode.NewDecoder(trfd)

			var trInfo models.TorrentFile

			if err := dec.Decode(&trInfo); err != nil {
				return fmt.Errorf("failed to decode torrent file")
			}

			fmt.Fprintf(os.Stderr, ">> Torrent file %s <<\n", torrentFileName)
			numOfPieces := len(trInfo.Info.Pieces) / 20
			totalSize := trInfo.Info.PieceLength * numOfPieces
			fmt.Fprintln(os.Stdout, "tracker: "+trInfo.Announce)
			fmt.Fprintln(os.Stdout, "total size: "+humanize.Bytes(uint64(totalSize)))
			fmt.Fprintln(os.Stderr, ">> FILES <<")
			files := trInfo.Info.Files
			if len(files) == 0 {
				name, size := trInfo.Info.Name, trInfo.Info.Length
				fmt.Fprintf(os.Stderr, "%s :: %s\n", name, humanize.Bytes(uint64(size)))
			} else {
				for _, file := range files {
					name, size := strings.Join(file.Path, "/"), file.Length
					fmt.Fprintf(os.Stderr, "%s :: %s\n", name, humanize.Bytes(uint64(size)))
				}
			}
			return nil

		},
	}

	return cmd

}
