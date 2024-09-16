package asciiart

import (
	"fmt"
	"io"
	"os"
)

func ReadF(name string) ([95][]byte, error) {
	file, err := os.Open(name)
	if err != nil {
		return [95][]byte{}, err
	}
	defer file.Close()

	dataIn, err := io.ReadAll(file)
	if err != nil {
		fmt.Println(err.Error())
		return [95][]byte{}, err
	}
	newTab := [95][]byte{}
	count := 0
	curnnt := 0
	for i := 1; i < len(dataIn); i++ {
		newTab[curnnt] = append(newTab[curnnt], dataIn[i])
		if dataIn[i] == 10 {
			count++
		}
		if count == 8 {
			curnnt++
			count = 0
			i++
		}
	}
	return newTab, nil
}
