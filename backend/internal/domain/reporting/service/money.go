package service

import (
	"strings"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// Mata uang tanpa pecahan menurut ISO 4217, ditambah rupiah yang sennya tidak dipakai.
// Samakan dengan CURRENCIES_WITHOUT_CENTS di frontend (useFormat.ts).
const currenciesWithoutCents = "IDR BIF CLP DJF GNF ISK JPY KMF KRW PYG RWF UGX VND VUV XAF XOF XPF"

// centDigits dibatasi dua karena database menyimpan dua angka desimal.
func centDigits(currency string) int {
	if strings.Contains(currenciesWithoutCents, currency) {
		return 0
	}
	return 2
}

func formatMoney(amount float64, currency, locale string) string {
	return message.NewPrinter(language.Make(locale)).Sprintf("%.*f", centDigits(currency), amount)
}
