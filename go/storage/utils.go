package main

type memaddr uint16

type fatishPtr struct {
	Start memaddr
	Len   uint8
}

func findFirstNull(runes []rune) int {
	for i, r := range runes {
		if r == '\u0000' {
			return i // Return the index of the first null character
		}
	}
	return -1 // Return -1 if no null character is found
}
