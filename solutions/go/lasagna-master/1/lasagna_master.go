package lasagnamaster

// PreparationTime function calculates the amount of time each layer will take to bake
func PreparationTime(layers []string, avgPrepTime int) int {
    if avgPrepTime == 0 {
        avgPrepTime = 2
    }

    return len(layers) * avgPrepTime
}

// Quantities function calculates the amount of sauce and noodles required for the recipe
func Quantities(layers []string) (int, float64) {
	var noodleSpent int
    var sauceSpent float64
    
	for _, layer := range layers {
        switch layer {
            case "noodles":
            noodleSpent += 50
            case "sauce":
            sauceSpent += 0.2
        }
    }

    return noodleSpent, sauceSpent
}

// AddSecretIngredient function replaces the last item of the second argument with the last item of the first argument
func AddSecretIngredient(friendsList, myList []string) {
	myList[len(myList)-1] = friendsList[len(friendsList)-1]
}

// ScaleRecipe function scales the recipe down or up
func ScaleRecipe(quantities []float64, portions int) []float64 {
    if portions == 2 {
        return quantities
    }
    
    newQuantity := make([]float64, len(quantities))
	newPortion := float64(portions) / 2.0

	for i, value := range quantities {
        newQuantity[i] = value * newPortion
    }

	return newQuantity    
}