package blackjack

// ParseCard returns the integer value of a card following blackjack ruleset.
func ParseCard(card string) int {
	var value int
    switch card {
        case "ace":
        	value = 11
        break
        case "two":
        	value = 2
        break
        case "three":
        	value = 3
        break
        case "four":
        	value = 4
        break
        case "five":
        	value = 5
        break
        case "six":
        	value = 6
        break
        case "seven":
        	value = 7
        case "eight":
        	value = 8
        break
        case "nine":
        	value = 9
        break
        case "ten", "jack", "queen", "king":
        	value = 10
        break
        default:
        	value = 0
        break
    }
    return value
}

// FirstTurn returns the decision for the first turn, given two cards of the
// player and one card of the dealer.
func FirstTurn(card1, card2, dealerCard string) string {
	newCard1 := ParseCard(card1)
    newCard2 := ParseCard(card2)
    newDealerCard := ParseCard(dealerCard)
    var result string
    sumCards := newCard1 + newCard2

    switch {
        case newCard1 == 11 && newCard2 == 11:
        	result = "P"
        break
        case sumCards == 21 && newDealerCard < 10:
        	result = "W"
        break
        case sumCards == 21 && newDealerCard >= 10:
        	result = "S"
        break
        case sumCards >= 17 && sumCards <= 20:
        	result = "S"
        break
        case sumCards >= 12 && sumCards <= 16 && newDealerCard >= 7:
        	result = "H"
        break
        case sumCards >= 12 && sumCards <= 16 && newDealerCard < 7:
        	result = "S"
        break
        case sumCards <= 11:
        	result = "H"
        break
    }
    return result
}
