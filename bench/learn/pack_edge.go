package main

import "os"

// write packs every list of weights into the file that bloodhound starts with.
func write() error {
	var lists [3]string
	for i, path := range []string{"src/modules/grams/weights.tsv", "src/modules/letters/weights.tsv", "src/models/weights.tsv"} {
		file, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		lists[i] = string(file)
	}
	packed, err := pack(lists[0], lists[1], lists[2])
	if err != nil {
		return err
	}
	return os.WriteFile("src/read/weights.bin", packed, 0o644)
}
