package main

import (
	"fmt"
	"math"
	// "math"
	"os"
	"path/filepath"
	"strings"
)

const THRESHOLD = 100

type Bow map[string]int

func tokenize(message string) []string {
	tokens := strings.Fields(message)
	for i := range tokens {
		tokens[i] = strings.ToUpper(tokens[i])
	}
	return tokens
}

func addFileToBow(path string, bow Bow) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	for _, token := range tokenize(string(content)) {
		bow[token] += 1
	}
	return nil
}

func addDirToBow(path string, bow Bow) error {
	return filepath.WalkDir(path, func(path string, d os.DirEntry, err error) error {
		if d.IsDir() {
			return nil
		}
		return addFileToBow(path, bow)
	})
}

func totalCount(bow Bow) int {
	count := 0
	for word := range bow {
        f := bow[word]
        if f < THRESHOLD {
            continue
        }
		count += f
	}
	return count
}

func classifyFile(ham Bow, hamTotalCount int, spam Bow, spamTotalCount int, filePath string) (float64, float64, error) {
	totalCount := hamTotalCount + spamTotalCount

	fileBow := Bow{}
	err := addFileToBow(filePath, fileBow)
	if err != nil {
		return 0, 0, err
	}
	dp := 0.0
	hamDp := 0.0
	spamDp := 0.0
	hamP := math.Log(float64(hamTotalCount) / float64(totalCount))
	spamP := math.Log(float64(spamTotalCount) / float64(totalCount))
	for token := range fileBow {
		n := spam[token] + ham[token]
        if n < THRESHOLD {
            continue
        }
		if ham[token] != 0 {
			hamDp += math.Log(float64(ham[token]) / float64(hamTotalCount))
		}
		if spam[token] != 0 {
			spamDp += math.Log(float64(spam[token]) / float64(spamTotalCount))
		}
		if n != 0 {
			dp += math.Log(float64(n) / float64(totalCount))
		}
	}
	return spamDp + spamP - dp, hamDp + hamP - dp, nil
}

func classifyDir(ham Bow, hamTotalCount int, spam Bow, spamTotalCount int, dirPath string) (int, int, error) {
	hamOutcomeCount := 0
	spamOutcomeCount := 0
    err := filepath.WalkDir(dirPath, func(filePath string, d os.DirEntry, err error) error {
		if d.IsDir() {
			return nil
		}
		spamP, hamP, err := classifyFile(ham, hamTotalCount, spam, spamTotalCount, filePath)
		if err != nil {
			return err
		}
		if spamP > hamP {
			spamOutcomeCount += 1
		} else {
			hamOutcomeCount += 1
		}
		return nil
	})
    return spamOutcomeCount, hamOutcomeCount, err
}

func main() {
	fmt.Println("Training...")
	ham := Bow{}
	spam := Bow{}
	for i := 1; i <= 5; i++ {
		err := addDirToBow(fmt.Sprintf("./enron%v/ham/", i), ham)
		if err != nil {
			panic(err)
		}
		err = addDirToBow(fmt.Sprintf("./enron%v/spam/", i), spam)
		if err != nil {
			panic(err)
		}
	}

	hamTotalCount := totalCount(ham)
	spamTotalCount := totalCount(spam)

	fmt.Println("Classifying ham...")
    spamOutcomeCount, hamOutcomeCount, err := classifyDir(ham, hamTotalCount, spam, spamTotalCount, "./enron6/ham")
	if err != nil {
		panic(err)
	}

	fmt.Printf("  spamCount = %v\n", spamOutcomeCount)
	fmt.Printf("  hamCount = %v\n", hamOutcomeCount)

	fmt.Println("Classifying spam...")
    spamOutcomeCount, hamOutcomeCount, err = classifyDir(ham, hamTotalCount, spam, spamTotalCount, "./enron6/spam")
	if err != nil {
		panic(err)
	}

	fmt.Printf("  spamCount = %v\n", spamOutcomeCount)
	fmt.Printf("  hamCount = %v\n", hamOutcomeCount)
}
