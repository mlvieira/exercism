// Package weather to forecast the current weather.
package weather

var (
    // CurrentCondition indicates the current condition of the weather.
	CurrentCondition string
	// CurrentLocation indicates the current location of the weather.
    CurrentLocation  string
)

// Forecast returns a string with the current weather forecasted.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
