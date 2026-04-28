package main

import (
	"fmt"
	"strings"
)

type Urun struct {
	Ad    string
	Fiyat float64
}

func main() {
	var urunler []Urun
	var toplam float64

	fmt.Println("-- Alışveriş Listesi Oluşturucu --")
	fmt.Println("Çıkmak için 'tamam' yazın.")
	fmt.Println(" ürünü silmek için 'kaldır' yazın.")

	for {
		var urunAd string

		fmt.Print("Eklenecek ürün: ")
		fmt.Scanln(&urunAd)

		urunAd = strings.ToLower(urunAd)

		// ÇIKIŞ
		if urunAd == "tamam" {
			break
		}

		// SİLME
		if urunAd == "kaldır" {
	var silinecekUrun string
	fmt.Print("Silinecek ürün: ")
	fmt.Scanln(&silinecekUrun)
	silinecekUrun = strings.ToLower(silinecekUrun)

	bulundu := false

	for i, urun := range urunler {
		if strings.ToLower(urun.Ad) == silinecekUrun {
			toplam -= urun.Fiyat
			urunler = append(urunler[:i], urunler[i+1:]...)
			fmt.Printf("'%s' kaldırıldı.\n", urun.Ad)
			bulundu = true
			break
		}
	}

	if !bulundu {
		fmt.Println("Ürün bulunamadı.")
	}

	continue
}

		// NORMAL EKLEME
		var fiyat float64
		fmt.Print("Ürünün fiyatı: ")
		fmt.Scanln(&fiyat)

		if urunAd != "" {
			urunler = append(urunler, Urun{
				Ad:    urunAd,
				Fiyat: fiyat,
			})
			toplam += fiyat
		}
	}

	fmt.Println("\n--- ALIŞVERİŞ LİSTEN ---")

	if len(urunler) == 0 {
		fmt.Println("Liste boş.")
		return
	}

	for i, urun := range urunler {
		fmt.Printf("%d. %s - %.2f TL\n", i+1, urun.Ad, urun.Fiyat)
	}

	fmt.Printf("\nToplam: %.2f TL\n", toplam)
}