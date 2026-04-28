 package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Ürün struct {
	Ad    string
	Fiyat float64
}

func Alisveris() {
	var urunler []Ürün

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("-- Alışveriş Listesi (Komut Sistemi) --")
	fmt.Println("Komutlar:")
	fmt.Println("ekle elma 10")
	fmt.Println("sil elma")
	fmt.Println("liste")
	fmt.Println("çık")

	for {
		fmt.Print("\n> ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		parcalar := strings.Split(input, " ")

		komut := strings.ToLower(parcalar[0])

		switch komut {

		// 🔹 EKLE
		case "ekle":
			if len(parcalar) < 3 {
				fmt.Println("Kullanım: ekle elma 10")
				continue
			}

			ad := parcalar[1]
			fiyat, err := strconv.ParseFloat(parcalar[2], 64)

			if err != nil {
				fmt.Println("Geçersiz fiyat!")
				continue
			}

			urunler = append(urunler, Ürün{Ad: ad, Fiyat: fiyat})
			fmt.Println("Ürün eklendi.")

		// 🔹 SİL
		case "sil":
			if len(parcalar) < 2 {
				fmt.Println("Kullanım: sil elma")
				continue
			}

			silinecek := strings.ToLower(parcalar[1])
			bulundu := false

			for i, urun := range urunler {
				if strings.ToLower(urun.Ad) == silinecek {
					urunler = append(urunler[:i], urunler[i+1:]...)
					fmt.Println("Ürün silindi.")
					bulundu = true
					break
				}
			}

			if !bulundu {
				fmt.Println("Ürün bulunamadı.")
			}

		// 🔹 LİSTE
		case "liste":
			if len(urunler) == 0 {
				fmt.Println("Liste boş.")
				continue
			}

			toplam := 0.0

			for i, urun := range urunler {
				fmt.Printf("%d. %s - %.2f TL\n", i+1, urun.Ad, urun.Fiyat)
				toplam += urun.Fiyat
			}

			fmt.Printf("Toplam: %.2f TL\n", toplam)

		// 🔹 ÇIKIŞ
		case "çık":
			fmt.Println("Program kapatılıyor...")
			return

		default:
			fmt.Println("Bilinmeyen komut.")
		}
	}
}