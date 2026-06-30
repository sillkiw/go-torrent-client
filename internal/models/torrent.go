package models

// Parse torrent file to this struct (https://wiki.theory.org/BitTorrentSpecification)
type TorrentFile struct {
	Info     info   `bencode:"info"`
	Announce string `bencode:"announce"`
}

// Info in torrent file
type info struct {
	PieceLength int `bencode:"piece length"`
	// Pieces concatenation of all 20-byte SHA1 hash values, one per piece
	Pieces  string `bencode:"pieces"`
	Private int    `bencode:"private"`
	Name    string `bencode:"name"`
	Length  int    `bencode:"length"`
	MDM5Sum string `bencode:"mdm5sum"`
	// Files list of all files (if the torrent has more than one file)
	Files []file `bencode:"files"`
}

type file struct {
	Length  int      `bencode:"length"`
	MDM5Sum string   `bencode:"mdm5sum"`
	Path    []string `bencode:"path"`
}
