package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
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
	GuestName string
	Room      Room
	RoomCount int
	Guests    int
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

// Helper untuk membaca satu baris teks dari terminal
func readLine(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

// Helper untuk membaca angka bulat dari terminal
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
	guestName := readLine(reader, "Nama Tamu             : ")
	for guestName == "" {
		fmt.Println("Nama tamu tidak boleh kosong.")
		guestName = readLine(reader, "Nama Tamu             : ")
	}

	var selectedRoom Room
	for {
		roomChoice := readLine(reader, "Pilih ID Kamar (1-4)  : ")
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

	roomCount := readInt(reader, "Jumlah Kamar          : ")
	guests := readInt(reader, "Jumlah Tamu           : ")

	booking := BookingInput{
		GuestName: guestName,
		Room:      selectedRoom,
		RoomCount: roomCount,
		Guests:    guests,
	}

	fmt.Println("\n--- DATA RESERVASI SEMENTARA ---")
	fmt.Printf("Nama Tamu    : %s\n", booking.GuestName)
	fmt.Printf("Tipe Kamar   : %s (%s / malam)\n", booking.Room.Name, formatIDR(booking.Room.Price))
	fmt.Printf("Jumlah Kamar : %d kamar\n", booking.RoomCount)
	fmt.Printf("Jumlah Tamu  : %d orang\n", booking.Guests)
}
