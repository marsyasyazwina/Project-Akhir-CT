package main

import "fmt"

func main() {

    // TIPE DATA & STRUKTUR DATA 

    rates := map[string]float64{
        "IDR": 1,     
        "USD": 16740, 
        "EUR": 18100, 
        "JPY": 107,  
        "SGD": 12880, 
    }

    var jumlah float64
    var mataUangAsal,mataUangTujuan string
    repeat := true

    fmt.Println("Sistem converter mata uang berbased IDR")
    
	// Looping

    for repeat {

        fmt.Println("\nMata uang yang tersedia:")
        for currency := range rates {
            fmt.Print(currency, " ")
        }
        fmt.Println()

        fmt.Print("\nMasukkan jumlah mata uang:")
        fmt.Scanln(&jumlah)


		// Percabangan
		
        if jumlah <= 0 {
            fmt.Println("Jumlah yang di input harus lebih dari 0")
            continue
        }

        fmt.Print("From: ")
        fmt.Scanln(&mataUangAsal)

        fmt.Print("To: ")
        fmt.Scanln(&mataUangTujuan)

        rateFrom, okFrom := rates[mataUangAsal]
        rateTo, okTo := rates[mataUangTujuan]

        if !okFrom || !okTo {
            fmt.Println("Mata uang tidak ada di sini")
        } else {
            // langkah pertama adalah kita mengubah mata uang lain ke IDR
            valueInIDR := jumlah * rateFrom

            // langkah kedua, mengubah mata uang lain ke IDR
            result := valueInIDR / rateTo

            fmt.Printf(
                "Hasil: %.2f %s = %.2f %s\n",
                jumlah, mataUangAsal, result, mataUangTujuan,
            )
        }

        var pilih string
        fmt.Print("\nIngin menghitung lagi? Pilih opsi (y/n): ")
        fmt.Scanln(&pilih)

        switch pilih {
        case "y", "Y":
            repeat = true
        case "n", "N":
            repeat = false
            fmt.Println("Baik")
        default:
            fmt.Println("Mata uang yang anda masukan tidak dapat dikenali")
            repeat = false
        }
    }
}
