package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

type Room struct {
	ID       string
	Name     string
	Price    float64
	Capacity int
}

type Addon struct {
	ID    string
	Name  string
	Price float64
}

type PricingRules struct {
	WeekendPct float64
	PeakPct    float64
	Disc3Pct   float64
	Disc7Pct   float64
	TaxPct     float64
}

type BookingInput struct {
	GuestName     string
	Room          Room
	RoomCount     int
	Guests        int
	CheckIn       time.Time
	CheckOut      time.Time
	SelectedAddon []Addon
}

type QuoteResult struct {
	Nights        int
	WeekendNights int
	PeakNights    int
	BaseTotal     float64
	WeekendFee    float64
	PeakFee       float64
	DiscountPct   float64
	DiscountAmt   float64
	AddonsTotal   float64
	TaxAmount     float64
	GrandTotal    float64
}

func formatIDR(amount float64) string {
	val := int64(math.Round(amount))
	s := fmt.Sprintf("%d", val)
	if val < 0 {
		s = s[1:]
	}
	var out []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, byte(c))
	}
	if val < 0 {
		return "-Rp " + string(out)
	}
	return "Rp " + string(out)
}

func readLine(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func readInt(reader *bufio.Reader, prompt string) int {
	for {
		text := readLine(reader, prompt)
		val, err := strconv.Atoi(text)
		if err == nil && val > 0 {
			return val
		}
		fmt.Println("Input tidak valid. Masukkan angka bulat lebih dari 0.")
	}
}

func readDate(reader *bufio.Reader, prompt string) time.Time {
	const layout = "2006-01-02"
	for {
		text := readLine(reader, prompt)
		t, err := time.ParseInLocation(layout, text, time.Local)
		if err == nil {
			return t
		}
		fmt.Println("Format tanggal salah. Gunakan format YYYY-MM-DD (contoh: 2026-12-25).")
	}
}

func readAddons(reader *bufio.Reader, addons []Addon) []Addon {
	fmt.Println("\nPilih Fasilitas Tambahan (pisahkan dengan koma, contoh: 1,2)")
	fmt.Println("Tekan Enter langsung jika tidak memilih fasilitas tambahan.")

	for {
		input := readLine(reader, "ID Add-ons (1-3 / kosong)      : ")
		if input == "" {
			return nil
		}

		parts := strings.Split(input, ",")
		selected := []Addon{}
		seen := map[string]bool{}
		valid := true

		for _, p := range parts {
			id := strings.TrimSpace(p)
			if id == "" || seen[id] {
				continue
			}

			found := false
			for _, a := range addons {
				if a.ID == id {
					selected = append(selected, a)
					seen[id] = true
					found = true
					break
				}
			}

			if !found {
				fmt.Printf("ID add-on '%s' tidak ditemukan. Pilih antara 1 sampai 3.\n", id)
				valid = false
				break
			}
		}

		if valid {
			return selected
		}
	}
}

func calculateQuote(in BookingInput, rules PricingRules) QuoteResult {
	roomCount := max(1, in.RoomCount)
	nights := int(math.Round(in.CheckOut.Sub(in.CheckIn).Hours() / 24))
	nights = max(1, nights)

	weekendNights := 0
	peakNights := 0

	for i := 0; i < nights; i++ {
		cur := in.CheckIn.AddDate(0, 0, i)
		wd := cur.Weekday()
		if wd == time.Friday || wd == time.Saturday || wd == time.Sunday {
			weekendNights++
		}
		m := cur.Month()
		if m == time.June || m == time.July || m == time.December {
			peakNights++
		}
	}

	baseTotal := in.Room.Price * float64(nights) * float64(roomCount)
	weekendFee := in.Room.Price * float64(roomCount) * float64(weekendNights) * (rules.WeekendPct / 100.0)
	peakFee := in.Room.Price * float64(roomCount) * float64(peakNights) * (rules.PeakPct / 100.0)

	subtotal := baseTotal + weekendFee + peakFee

	discountPct := 0.0
	if nights >= 7 {
		discountPct = rules.Disc7Pct
	} else if nights >= 3 {
		discountPct = rules.Disc3Pct
	}
	discountAmt := subtotal * (discountPct / 100.0)
	roomAfterDiscount := subtotal - discountAmt

	addonsTotal := 0.0
	for _, a := range in.SelectedAddon {
		addonsTotal += a.Price * float64(roomCount)
	}

	taxable := roomAfterDiscount + addonsTotal
	taxAmount := taxable * (rules.TaxPct / 100.0)
	grandTotal := taxable + taxAmount

	return QuoteResult{
		Nights:        nights,
		WeekendNights: weekendNights,
		PeakNights:    peakNights,
		BaseTotal:     baseTotal,
		WeekendFee:    weekendFee,
		PeakFee:       peakFee,
		DiscountPct:   discountPct,
		DiscountAmt:   discountAmt,
		AddonsTotal:   addonsTotal,
		TaxAmount:     taxAmount,
		GrandTotal:    grandTotal,
	}
}

func printReceipt(in BookingInput, res QuoteResult, rules PricingRules) {
	maxCapacity := in.Room.Capacity * in.RoomCount

	fmt.Println("\n===============================================")
	fmt.Println("       GRAND NDRORA HOTEL — STRUK RESERVASI    ")
	fmt.Println("===============================================")
	fmt.Printf("Tamu            : %s\n", in.GuestName)
	fmt.Printf("Kamar           : %s (x%d)\n", in.Room.Name, in.RoomCount)
	fmt.Printf("Jumlah Tamu     : %d orang (maks. %d orang)\n", in.Guests, maxCapacity)
	if in.Guests > maxCapacity {
		fmt.Println("Catatan         : Melebihi kapasitas standar, perlu extra bed.")
	}
	fmt.Printf("Check-in        : %s\n", in.CheckIn.Format("02 Jan 2006"))
	fmt.Printf("Check-out       : %s (%d malam)\n", in.CheckOut.Format("02 Jan 2006"), res.Nights)
	fmt.Println("-----------------------------------------------")
	fmt.Printf("Tarif Dasar     : %s\n", formatIDR(res.BaseTotal))
	if res.WeekendFee > 0 {
		fmt.Printf("Akhir Pekan     : +%s (%d malam, %.0f%%)\n", formatIDR(res.WeekendFee), res.WeekendNights, rules.WeekendPct)
	}
	if res.PeakFee > 0 {
		fmt.Printf("Musim Ramai     : +%s (%d malam, %.0f%%)\n", formatIDR(res.PeakFee), res.PeakNights, rules.PeakPct)
	}
	if res.DiscountAmt > 0 {
		fmt.Printf("Diskon (%.0f%%)    : -%s\n", res.DiscountPct, formatIDR(res.DiscountAmt))
	}
	if len(in.SelectedAddon) > 0 {
		var addonNames []string
		for _, a := range in.SelectedAddon {
			addonNames = append(addonNames, a.Name)
		}
		fmt.Printf("Add-ons         : %s (%s)\n", formatIDR(res.AddonsTotal), strings.Join(addonNames, ", "))
	} else {
		fmt.Printf("Add-ons         : %s\n", formatIDR(0))
	}
	fmt.Printf("Pajak (%.0f%%)     : %s\n", rules.TaxPct, formatIDR(res.TaxAmount))
	fmt.Println("-----------------------------------------------")
	fmt.Printf("TOTAL BAYAR     : %s\n", formatIDR(res.GrandTotal))
	fmt.Println("===============================================")
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	rooms := []Room{
		{ID: "1", Name: "Standard Room", Price: 550000, Capacity: 2},
		{ID: "2", Name: "Deluxe Room", Price: 850000, Capacity: 2},
		{ID: "3", Name: "Family Room", Price: 1250000, Capacity: 4},
		{ID: "4", Name: "Executive Suite", Price: 1650000, Capacity: 3},
	}

	addons := []Addon{
		{ID: "1", Name: "Sarapan Prasmanan", Price: 150000},
		{ID: "2", Name: "Paket Spa & Relaksasi", Price: 300000},
		{ID: "3", Name: "Antar-Jemput Bandara", Price: 250000},
	}

	rules := PricingRules{
		WeekendPct: 20,
		PeakPct:    25,
		Disc3Pct:   10,
		Disc7Pct:   20,
		TaxPct:     11,
	}

	for {
		fmt.Println("\n=== GRAND NDRORA HOTEL — SISTEM RESERVASI ===")
		fmt.Println("\nDaftar Tipe Kamar:")
		for _, r := range rooms {
			fmt.Printf("%s. %-16s | %s / malam | Kapasitas: %d orang\n", r.ID, r.Name, formatIDR(r.Price), r.Capacity)
		}

		fmt.Println("\nDaftar Fasilitas Tambahan (Add-ons):")
		for _, a := range addons {
			fmt.Printf("%s. %-22s | %s / kamar\n", a.ID, a.Name, formatIDR(a.Price))
		}

		fmt.Println("\n--- FORM INPUT RESERVASI ---")
		guestName := readLine(reader, "Nama Tamu                      : ")
		for guestName == "" {
			fmt.Println("Nama tamu tidak boleh kosong.")
			guestName = readLine(reader, "Nama Tamu                      : ")
		}

		var selectedRoom Room
		for {
			roomChoice := readLine(reader, "Pilih ID Kamar (1-4)           : ")
			found := false
			for _, r := range rooms {
				if r.ID == roomChoice {
					selectedRoom = r
					found = true
					break
				}
			}
			if found {
				break
			}
			fmt.Println("ID kamar tidak ditemukan. Silakan pilih antara 1 sampai 4.")
		}

		roomCount := readInt(reader, "Jumlah Kamar                   : ")
		guests := readInt(reader, "Jumlah Tamu                    : ")

		checkIn := readDate(reader, "Tanggal Check-in (YYYY-MM-DD)  : ")
		var checkOut time.Time
		for {
			checkOut = readDate(reader, "Tanggal Check-out (YYYY-MM-DD) : ")
			if checkOut.After(checkIn) {
				break
			}
			fmt.Println("Tanggal check-out harus setelah tanggal check-in.")
		}

		selectedAddons := readAddons(reader, addons)

		booking := BookingInput{
			GuestName:     guestName,
			Room:          selectedRoom,
			RoomCount:     roomCount,
			Guests:        guests,
			CheckIn:       checkIn,
			CheckOut:      checkOut,
			SelectedAddon: selectedAddons,
		}

		result := calculateQuote(booking, rules)
		printReceipt(booking, result, rules)

		again := strings.ToLower(readLine(reader, "\nBuat reservasi lain? (y/n): "))
		if again != "y" && again != "ya" {
			fmt.Println("Terima kasih telah menggunakan sistem reservasi Grand NdroRa Hotel.")
			break
		}
	}
}
