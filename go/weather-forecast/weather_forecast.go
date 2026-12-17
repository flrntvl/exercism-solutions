// Package weather provides tools to forecast
// the current weather condition of various cities in Goblinocus.
package weather

var (
	// CurrentCondition represents the current weather condition.
	CurrentCondition string
	// CurrentLocation represents the city for which the weather is forecast.
	CurrentLocation string
)

// Forecast returns a string describing the current weather condition for the given city.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
