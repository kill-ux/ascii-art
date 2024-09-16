package asciiart

import "fmt"

func Art(str string) {
	// split any words with '\n' and add it to []string
	strTab := SplitWhitelines(str)

	// string not printable so it exit
	for _, char := range str {
		if (char < 32 || char > 126) && char != 10 {
			fmt.Println("Your string is not printable")
			return
		}
	}

	// reade file
	data, err := ReadF("standard.txt")
	if err != nil {
		return
	}

	// return the index of last line
	index := LastLine(strTab)
	// remove '\n' after the word if it's not the last word
	for i := 0; i < index; i++ {
		if i != 0 && i != len(strTab)-1 && strTab[i] == "\n" && strTab[i-1] != "\n" {
			strTab = append(strTab[:i], strTab[i+1:]...)
		}
	}

	// range the table
	for _, word := range strTab {
		Tab := [][]byte{}
		// if the word equal '\n'  print line
		if word == "\n" {
			fmt.Print("\n")
		} else {
			// the ascii of the characteres change to the index in the data 'Tab'
			for _, char := range word {
				Tab = append(Tab, data[char-32])
			}
			end := false
			// range the table
			for i := 0; i < len(Tab); i++ {
				// line
				stdChar := Tab[i]
				for j := 0; j < len(stdChar); j++ {
					if stdChar[j] != 10 {
						fmt.Print(string(stdChar[j]))
					} else {
						// last char(article) and last byte in the char
						if i == len(Tab)-1 && j == len(stdChar)-1 {
							end = true
						}
						// delete that printed
						if len(stdChar) > 0 {
							Tab[i] = stdChar[j+1:]
						}
						break
					}
				}
				// last char so \n
				if i == len(Tab)-1 {
					fmt.Println()
					// return the first char(article)
					i = -1
				}
				if end {
					break
				}
			}
		}

	}
}
