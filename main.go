package main

import "fmt"

// Konstanta NMAX sesuai soal
const NMAX = 100

// Definisi tipe data applicant
type Applicant struct {
	ID           string
	Name         string
	TestGrade    float64
	TestDuration int
}

// Definisi tipe data applicants (array berukuran tetap)
type Applicants [NMAX]Applicant

// Procedure salinLolos
// Catatan Go: array in/out dikirim sebagai pointer
func SalinLolos(A *Applicants, n int, batas float64, B *Applicants, m *int) {
	*m = 0
	for i := 0; i < n; i++ {
		if (*A)[i].TestGrade >= batas {
			(*B)[*m] = (*A)[i]
			*m++
		}
	}
}

// Function rataDurasi
func RataDurasi(B *Applicants, m int) float64 {
	if m == 0 {
		return 0.0
	}
	
	total := 0.0
	for i := 0; i < m; i++ {
		total += float64((*B)[i].TestDuration)
	}
	
	return total / float64(m)
}

func main() {
	var A, B Applicants
	var n, m int
	var batas float64
	var id, name string
	var grade float64
	var duration int

	n = 0

	// Membaca input data pelamar
	for {
		fmt.Scan(&id)
		if id == "END" {
			break
		}
		fmt.Scan(&name, &grade, &duration)
		
		A[n] = Applicant{
			ID:           id,
			Name:         name,
			TestGrade:    grade,
			TestDuration: duration,
		}
		n++
	}
	
	// Membaca batas kelulusan
	fmt.Scan(&batas)

	// 1. Mencetak Data Awal
	fmt.Println("Data awal:")
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %.1f %d\n", A[i].ID, A[i].Name, A[i].
					TestGrade, A[i].TestDuration)
	}

	// 2. Memanggil procedure salinLolos (mengirim pointer array)
	SalinLolos(&A, n, batas, &B, &m)

	// 3. Mencetak Pelamar yang Lolos
	fmt.Printf("\nPelamar lolos (nilai >= %.1f):\n", batas)
	if m == 0 {
		fmt.Println("Tidak ada pelamar yang lolos")
	} else {
		for i := 0; i < m; i++ {
			fmt.Printf("%s %s %.1f %d\n", B[i].ID, B[i].Name, B[i].TestGrade, B[i].TestDuration)
		}
	}

	// 4. Mencetak Jumlah dan Rata-rata Durasi
	fmt.Printf("\nJumlah pelamar lolos: %d\n", m)
	if m > 0 {
		rata := RataDurasi(&B, m)
		fmt.Printf("Rata-rata durasi: %.2f menit\n", rata)
	} else {
		fmt.Println("Tidak ada pelamar yang lolos")
	}
}


// package main

// import "fmt"

// // Konstanta NMAX sesuai soal
// const NMAX = 9999

// // Definisi tipe array of string
// type arrString [NMAX]string

// // Procedure bacaData
// func bacaData(A *arrString, n *int) {
// 	fmt.Scan(n)
// 	for i := 0; i < *n; i++ {
// 		fmt.Scan(&(*A)[i])
// 	}
// }

// // Procedure cetakData
// // FS: seluruh elemen tampil dipisahkan koma dan diakhiri titik
// func cetakData(A *arrString, n int) {
// 	for i := 0; i < n; i++ {
// 		if i < n-1 {
// 			fmt.Printf("%s, ", (*A)[i])
// 		} else {
// 			fmt.Printf("%s.", (*A)[i])
// 		}
// 	}
// 	fmt.Println()
// }

// // Procedure sisipData
// // IS: A[0..n-1] terdefinisi, 1 <= p <= n+1
// // FS: x berada pada posisi ke-p, elemen setelahnya bergeser ke kanan, n bertambah 1
// func sisipData(A *arrString, n *int, p int, x string) {
// 	pos := p - 1 // konversi dari 1-indexed ke 0-indexed
// 	// Geser elemen ke kanan mulai dari belakang
// 	for i := *n; i > pos; i-- {
// 		(*A)[i] = (*A)[i-1]
// 	}
// 	(*A)[pos] = x
// 	*n++
// }

// // Procedure hapusData
// // IS: A[0..n-1] terdefinisi, 1 <= q <= n
// // FS: elemen pada posisi ke-q terhapus, elemen setelahnya bergeser ke kiri, n berkurang 1
// func hapusData(A *arrString, n *int, q int) {
// 	pos := q - 1 // konversi dari 1-indexed ke 0-indexed
// 	// Geser elemen ke kiri
// 	for i := pos; i < *n-1; i++ {
// 		(*A)[i] = (*A)[i+1]
// 	}
// 	*n--
// }

// func main() {
// 	var A arrString
// 	var n, p, q int
// 	var newName string

// 	// Baca data awal
// 	bacaData(&A, &n)

// 	// Cetak data awal
// 	fmt.Print("Data awal: ")
// 	cetakData(&A, n)

// 	// Baca posisi sisip dan nama baru, lalu sisipkan
// 	fmt.Scan(&p, &newName)
// 	sisipData(&A, &n, p, newName)

// 	// Cetak setelah penyisipan
// 	fmt.Print("Setelah penyisipan: ")
// 	cetakData(&A, n)

// 	// Baca posisi hapus, lalu hapus
// 	fmt.Scan(&q)
// 	hapusData(&A, &n, q)

// 	// Cetak setelah penghapusan
// 	fmt.Print("Setelah penghapusan: ")
// 	cetakData(&A, n)
// }