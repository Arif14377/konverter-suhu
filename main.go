package main

import "fmt"

func celciusToFahrenheit(suhuCelcius float64) float64 {
	suhuFahrenheit := (9.0 / 5.0 * suhuCelcius) + 32
	return suhuFahrenheit
}

func celciusToKelvin(suhuCelcius float64) float64 {
	suhuKelvin := suhuCelcius + 273.15
	return suhuKelvin
}

func fahrenheitToCelcius(suhuFahrenheit float64) float64 {
	suhuCelcius := (suhuFahrenheit - 32) * (5.0 / 9.0)
	return suhuCelcius
}

func fahrenheitToKelvin(suhuFahrenheit float64) float64 {
	suhuKelvin := (suhuFahrenheit + 459.67) * (5.0 / 9.0)
	return suhuKelvin
}

func kelvinToCelcius(suhuKelvin float64) float64 {
	suhuCelcius := suhuKelvin - 273.15
	return suhuCelcius
}

func kelvinToFahrenheit(suhuKelvin float64) float64 {
	suhuFahrenheit := (suhuKelvin * (9.0 / 5.0)) - 459.67
	return suhuFahrenheit
}

func main() {
	fmt.Println("Masukkan kalkulator suhu yang ingin dipakai")
	fmt.Println("1. Celcius ke Fahrenheit")
	fmt.Println("2. Celcius ke Kelvin")
	fmt.Println("3. Fahrenheit ke Celcius")
	fmt.Println("4. Fahrenheit ke Kelvin")
	fmt.Println("5. Kelvin ke Celcius")
	fmt.Println("6. Kelvin ke Fahrenheit")
	fmt.Println("Masukkan pilihan Anda: ")

	var pilihan int
	fmt.Scanf("%d", &pilihan)
	for pilihan < 1 || pilihan > 6 {
		fmt.Println("Kalkulator tidak tersedia, masukkan kalkulator pilihan Anda: ")
		fmt.Scanf("%d", &pilihan)
	}

	var suhu float64
	fmt.Println("Masukkan suhu: ")
	fmt.Scanf("%f", &suhu)

	var suhuAkhir float64

	switch pilihan {
	case 1:
		suhuAkhir = celciusToFahrenheit(suhu)
	case 2:
		suhuAkhir = celciusToKelvin(suhu)
	case 3:
		suhuAkhir = fahrenheitToCelcius(suhu)
	case 4:
		suhuAkhir = fahrenheitToKelvin(suhu)
	case 5:
		suhuAkhir = kelvinToCelcius(suhu)
	case 6:
		suhuAkhir = kelvinToFahrenheit(suhu)
	}

	fmt.Printf("Suhu akhir hasil konversi adalah : %.2f\n", suhuAkhir)
}
