package problemtwo

func Execute(input string) (int, error) {
	const seq = "roygbv"
	sum := 0
	j := 1

	for _, c := range input {
		steps := 1
		// used to check if c is part of seq, if its a unexpected rune, the loop breaks on fullLoop == len(seq)-1
		fullLoop := 0
	seqLoop:
		for {
			doBreak := false
			if j > len(seq)-1 { // keep it looping through seq until input ends
				j = 0
			}

			if c == rune(seq[j]) {
				sum += steps
				doBreak = true
			}

			steps++
			j++

			if doBreak || fullLoop == len(seq)-1 {
				break seqLoop
			}

			fullLoop++
		}
	}

	return sum, nil
}
