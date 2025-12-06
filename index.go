package main 
import "fmt"
// import "rsc.io/quote"


func hitungTahunKelahiran(umur float64) float64 {
	tahun_kelahiran := 2025 - umur
	return tahun_kelahiran
}



func main(){

	// tipe data
	nama := "Dimas"
	nilai1	:= 20
	nilai2 := 90
	
	// operasi
	rata_rata := (nilai1 + nilai2)/2

	fmt.Println("nilai rata rata", nama, "adalah ", rata_rata)

	// percobangan
	if rata_rata >= 70 {
		fmt.Println("nilai bagus")
	}else if rata_rata >= 50 && rata_rata <= 60{
		fmt.Println("nilai sedang")
	}else if rata_rata <= 40{
		fmt.Println("nilai kecil")
	}

	mahasiswa:= []string{
		"Dimas",
		"Inas",
	}

	// nilai
	for i := 0; i < len(mahasiswa); i++ {
		fmt.Println("mahasiswa ", mahasiswa[i])
	}
	
	// array 1 dimensi
	tinggi_badan :=[4]float32{165.5, 162}
	fmt.Println(tinggi_badan)

	// array 2 dimensi
	nilai2d := [3][2]int{
		{80, 90},
		{80, 90},
		{80, 90},
	}

	fmt.Println(nilai2d)

	hitungUmur := hitungTahunKelahiran(21)

	fmt.Println("tahun kelahiran", mahasiswa[0], "adalah", hitungUmur)

	// // fmt.Printf("bismillah belajar golang bisa cepat bisa")
	// fmt.Println(quote.Go())
}