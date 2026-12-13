package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type DNARecord struct {
	Sequence string
	Class    int
}
type DNAPair struct {
	Class         int
	Index         int
	HumanSequence string
	ChimpSequence string
}

func LoadDataset(filename string) ([]DNARecord, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 2

	_, err = reader.Read()
	if err != nil {
		return nil, err
	}

	var records []DNARecord

	for {
		row, err := reader.Read()

		if err == io.EOF {
			break
		}

		if err != nil {
			return nil, err
		}

		sequence := strings.TrimSpace(row[0])
		class, err := strconv.Atoi(strings.TrimSpace(row[1]))

		if err != nil {
			return nil, fmt.Errorf("class tidak valid: %v", err)
		}

		record := DNARecord{
			Sequence: sequence,
			Class:    class,
		}

		records = append(records, record)
	}

	return records, nil
}

func GroupByClass(records []DNARecord) map[int][]DNARecord {
	groups := make(map[int][]DNARecord)

	for _, record := range records {
		groups[record.Class] = append(groups[record.Class], record)
	}

	return groups
}
func PairByClass(humanGroups map[int][]DNARecord, chimpGroups map[int][]DNARecord) []DNAPair {
	var pairs []DNAPair

	for class := 0; class <= 6; class++ {
		humanRecords := humanGroups[class]
		chimpRecords := chimpGroups[class]

		jumlahPasangan := len(humanRecords)
		if len(chimpRecords) < jumlahPasangan {
			jumlahPasangan = len(chimpRecords)
		}

		for i := 0; i < jumlahPasangan; i++ {
			pair := DNAPair{
				Class:         class,
				Index:         i,
				HumanSequence: humanRecords[i].Sequence,
				ChimpSequence: chimpRecords[i].Sequence,
			}

			pairs = append(pairs, pair)
		}
	}

	return pairs
}
