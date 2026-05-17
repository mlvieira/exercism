package cars

// CalculateWorkingCarsPerHour calculates how many working cars are
// produced by the assembly line every hour.
func CalculateWorkingCarsPerHour(productionRate int, successRate float64) float64 {
	x := float64(successRate / 100)
    return float64(productionRate) * x
}

// CalculateWorkingCarsPerMinute calculates how many working cars are
// produced by the assembly line every minute.
func CalculateWorkingCarsPerMinute(productionRate int, successRate float64) int {
	carsPerHour := CalculateWorkingCarsPerHour(productionRate, successRate)
    return int(carsPerHour) / 60
}

// CalculateCost works out the cost of producing the given number of cars.
func CalculateCost(carsCount int) uint {
    const (
        batch = 10
        batchCost = 95000
        unitCost = 10000
    )

    batches := carsCount / 10
    remainder := carsCount % 10

    return uint(batches * batchCost + remainder * unitCost)
}
