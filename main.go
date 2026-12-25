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
	OccPct     float64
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

type StaySummary struct {
	Nights        int
	WeekendNights int
	PeakNights    int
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
			if id == "" {
				continue
			}
			if seen[id] {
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

func analyzeStay(checkIn, checkOut time.Time) StaySummary {
	nights := int(math.Round(checkOut.Sub(checkIn).Hours() / 24))
	if nights < 1 {
		nights = 1
	}

	weekendNights := 0
	peakNights := 0

	for i := 0; i < nights; i++ {
		cur := checkIn.AddDate(0, 0, i)
		wd := cur.Weekday()
		if wd == time.Friday || wd == time.Saturday || wd == time.Sunday {
			weekendNights++
		}
		m := cur.Month()
		if m == time.June || m == time.July || m == time.December {
			peakNights++
		}
	}

	return StaySummary{
		Nights:        nights,
		WeekendNights: weekendNights,
		PeakNights:    peakNights,
	}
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

	fmt.Println("=== GRAND NDRORA HOTEL — SISTEM RESERVASI ===")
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

	stay := analyzeStay(booking.CheckIn, booking.CheckOut)

	fmt.Println("\n--- RINGKASAN RESERVASI SEMENTARA ---")
	fmt.Printf("Nama Tamu         : %s\n", booking.GuestName)
	fmt.Printf("Tipe Kamar        : %s (%s / malam)\n", booking.Room.Name, formatIDR(booking.Room.Price))
	fmt.Printf("Jumlah Kamar      : %d kamar\n", booking.RoomCount)
	fmt.Printf("Jumlah Tamu       : %d orang\n", booking.Guests)
	fmt.Printf("Check-in          : %s\n", booking.CheckIn.Format("02 Jan 2006"))
	fmt.Printf("Check-out         : %s\n", booking.CheckOut.Format("02 Jan 2006"))
	fmt.Printf("Total Malam       : %d malam\n", stay.Nights)
	fmt.Printf("Malam Akhir Pekan : %d malam\n", stay.WeekendNights)
	fmt.Printf("Malam Musim Ramai : %d malam\n", stay.PeakNights)

	fmt.Print("Add-ons Dipilih   : ")
	if len(booking.SelectedAddon) == 0 {
		fmt.Println("-")
	} else {
		var names []string
		for _, a := range booking.SelectedAddon {
			names = append(names, a.Name)
		}
		fmt.Println(strings.Join(names, ", "))
	}
}
