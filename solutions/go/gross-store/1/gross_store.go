package gross

// Units stores the Gross Store unit measurements.
func Units() map[string]int {
	unit := map[string]int{}
	
    unit["quarter_of_a_dozen"] = 3
    unit["half_of_a_dozen"] = 6
    unit["dozen"] = 12
    unit["small_gross"] = 120
    unit["gross"] = 144
    unit["great_gross"] = 1728
    return unit
}

// NewBill creates a new bill.
func NewBill() map[string]int {
	return map[string]int{}
}

// AddItem adds an item to customer bill.
func AddItem(bill, units map[string]int, item, unit string) bool {
	unitValue, exists := units[unit]
    if !exists {
        return false
    }
    
    bill[item] += unitValue
    
    return true
}

// RemoveItem removes an item from customer bill.
func RemoveItem(bill, units map[string]int, item, unit string) bool {
	itemValue, exists := bill[item]
    if !exists {
        return false
    }

    unitValue, exists := units[unit]
    if !exists {
        return false
    }

    newQuantity := itemValue - unitValue
    if newQuantity < 0 {
        return false
    }

    if newQuantity == 0 {
        delete(bill, item)
        return true
    }

    bill[item] -= unitValue
    
    return true
}

// GetItem returns the quantity of an item that the customer has in his/her bill.
func GetItem(bill map[string]int, item string) (int, bool) {
	itemValue, exists := bill[item]
    if !exists {
        return 0, false
    }

    return itemValue, true
}
