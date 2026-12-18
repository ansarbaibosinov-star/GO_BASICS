package loan

func Fine(daysLate int) int {
	if daysLate <= 0 {
		return 0
	}
	fine := daysLate * 50

	if fine > 1000 {
		return 1000
	}
	return fine
}
