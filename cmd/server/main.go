package main

import (
 "database/sql"
 "html/template"
 "log"
 "net/http"
 "os"
 "path/filepath"
 "time"

 _ "github.com/go-sql-driver/mysql"
 "golang.org/x/crypto/bcrypt"
)

type App struct { DB *sql.DB; Templates *template.Template }

func main() {
 dsn := os.Getenv("DB_DSN"); if dsn == "" { log.Fatal("DB_DSN belum diatur; salin .env.example menjadi .env dan ekspor variabelnya") }
 addr := os.Getenv("APP_ADDR"); if addr == "" { addr = ":8080" }
 db, err := sql.Open("mysql", dsn); if err != nil { log.Fatal(err) }; defer db.Close()
 db.SetMaxOpenConns(10); db.SetMaxIdleConns(5); db.SetConnMaxLifetime(5*time.Minute)
 if err := db.Ping(); err != nil { log.Fatalf("koneksi database gagal: %v", err) }
 tmpl, err := template.ParseGlob(filepath.Join("templates", "**", "*.html")); if err != nil { log.Printf("catatan template: %v", err); tmpl, err = template.ParseGlob("templates/*.html"); if err != nil { log.Fatal(err) } }
 app := &App{DB: db, Templates: tmpl}
 mux := http.NewServeMux()
 mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
 mux.HandleFunc("/login", app.login)
 mux.HandleFunc("/logout", app.logout)
 mux.HandleFunc("/", app.auth(app.dashboard))
 mux.HandleFunc("/orders", app.auth(app.orders))
 mux.HandleFunc("/orders/new", app.auth(app.orderNew))
 mux.HandleFunc("/orders/status", app.auth(app.updateStatus))
 mux.HandleFunc("/customers", app.auth(app.customers))
 mux.HandleFunc("/services", app.auth(app.services))
 mux.HandleFunc("/machines", app.auth(app.machines))
 mux.HandleFunc("/expenses", app.auth(app.expenses))
 mux.HandleFunc("/payments", app.auth(app.payments))
 mux.HandleFunc("/reports", app.auth(app.reports))
 log.Printf("Vanessa Laundry berjalan di http://localhost%s", addr)
 log.Fatal(http.ListenAndServe(addr, securityHeaders(mux)))
}

func securityHeaders(next http.Handler) http.Handler { return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ w.Header().Set("X-Content-Type-Options","nosniff"); w.Header().Set("X-Frame-Options","DENY"); w.Header().Set("Referrer-Policy","strict-origin-when-cross-origin"); next.ServeHTTP(w,r) }) }
func (a *App) render(w http.ResponseWriter, name string, data any) { if err:=a.Templates.ExecuteTemplate(w,name,data); err!=nil { http.Error(w,"Gagal merender halaman",500) } }
func (a *App) auth(next http.HandlerFunc) http.HandlerFunc { return func(w http.ResponseWriter,r *http.Request){ c,e:=r.Cookie("vl_user"); if e!=nil || c.Value=="" { http.Redirect(w,r,"/login",http.StatusSeeOther); return }; next(w,r) } }
func (a *App) login(w http.ResponseWriter,r *http.Request) { if r.Method==http.MethodGet { a.render(w,"login",map[string]any{"Title":"Masuk"}); return }; if r.Method!=http.MethodPost { http.Error(w,"Method not allowed",405); return }; username:=r.FormValue("username"); password:=r.FormValue("password"); var id int; var hash string; err:=a.DB.QueryRow("SELECT id_pengguna,password_hash FROM pengguna WHERE username=?",username).Scan(&id,&hash); if err!=nil || !checkPassword(hash,password) { a.render(w,"login",map[string]any{"Title":"Masuk","Error":"Username atau kata sandi salah"}); return }; http.SetCookie(w,&http.Cookie{Name:"vl_user",Value:username,Path:"/",HttpOnly:true,SameSite:http.SameSiteLaxMode,MaxAge:8*60*60}); http.Redirect(w,r,"/",http.StatusSeeOther) }
func checkPassword(hash, password string) bool { return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil }
func (a *App) logout(w http.ResponseWriter,r *http.Request) { http.SetCookie(w,&http.Cookie{Name:"vl_user",Value:"",Path:"/",MaxAge:-1,HttpOnly:true}); http.Redirect(w,r,"/login",http.StatusSeeOther) }
func (a *App) dashboard(w http.ResponseWriter,r *http.Request) { var income,expense float64; var active,ready,unpaid int; _=a.DB.QueryRow("SELECT COALESCE(SUM(jumlah_bayar),0) FROM pembayaran WHERE tgl_bayar=CURDATE()").Scan(&income); _=a.DB.QueryRow("SELECT COALESCE(SUM(nominal),0) FROM pengeluaran WHERE tgl_pengeluaran=CURDATE()").Scan(&expense); _=a.DB.QueryRow("SELECT COUNT(*) FROM laundry_order WHERE status<>'Selesai'").Scan(&active); _=a.DB.QueryRow("SELECT COUNT(*) FROM laundry_order WHERE status='Siap Diambil/Diantar'").Scan(&ready); _=a.DB.QueryRow("SELECT COUNT(*) FROM laundry_order o WHERE o.total_tagihan>(SELECT COALESCE(SUM(p.jumlah_bayar),0) FROM pembayaran p WHERE p.id_order=o.id_order)").Scan(&unpaid); a.render(w,"dashboard",map[string]any{"Title":"Dashboard","Income":income,"Expense":expense,"Active":active,"Ready":ready,"Unpaid":unpaid}) }
func (a *App) orders(w http.ResponseWriter,r *http.Request) { rows,err:=a.DB.Query(`SELECT o.no_order,p.nama,o.tgl_masuk,o.tgl_estimasi,o.status,o.total_tagihan,(SELECT COALESCE(SUM(x.jumlah_bayar),0) FROM pembayaran x WHERE x.id_order=o.id_order) FROM laundry_order o JOIN pelanggan p ON p.id_pelanggan=o.id_pelanggan ORDER BY o.id_order DESC LIMIT 200`); if err!=nil { http.Error(w,"Gagal mengambil order",500); return }; defer rows.Close(); type Row struct { No,Customer,In,ETA,Status string; Total,Paid float64 }; list:=[]Row{}; for rows.Next(){ var x Row; var in,eta time.Time; if rows.Scan(&x.No,&x.Customer,&in,&eta,&x.Status,&x.Total,&x.Paid)==nil { x.In=in.Format("02-01-2006"); x.ETA=eta.Format("02-01-2006"); list=append(list,x) } }; a.render(w,"orders",map[string]any{"Title":"Daftar Order","Orders":list}) }
func (a *App) orderNew(w http.ResponseWriter,r *http.Request) { if r.Method==http.MethodGet { a.render(w,"form",map[string]any{"Title":"Order Baru","Message":"Form order dasar siap dikembangkan dengan detail layanan multi-baris."}); return }; http.Error(w,"Endpoint penyimpanan order perlu dilengkapi bersama validasi transaksi dan detail_order sebelum digunakan",501) }
func (a *App) updateStatus(w http.ResponseWriter,r *http.Request) { if r.Method!=http.MethodPost { http.Error(w,"Method not allowed",405); return }; http.Error(w,"Perubahan status harus memakai transaksi database dan validasi urutan status; endpoint belum diaktifkan",501) }
func (a *App) customers(w http.ResponseWriter,r *http.Request) { a.render(w,"form",map[string]any{"Title":"Data Pelanggan","Message":"Modul pelanggan: nama, nomor telepon, alamat, catatan, dan riwayat order."}) }
func (a *App) services(w http.ResponseWriter,r *http.Request) { a.render(w,"form",map[string]any{"Title":"Master Layanan","Message":"Modul layanan: kategori, kecepatan, satuan, harga satuan, durasi, dan status aktif."}) }
func (a *App) machines(w http.ResponseWriter,r *http.Request) { a.render(w,"form",map[string]any{"Title":"Master Mesin","Message":"Modul mesin: nama, tanggal beli, harga beli, dan status."}) }
func (a *App) expenses(w http.ResponseWriter,r *http.Request) { a.render(w,"form",map[string]any{"Title":"Pengeluaran","Message":"Modul pengeluaran: tanggal, kategori, mesin (wajib untuk servis), deskripsi, dan nominal."}) }
func (a *App) payments(w http.ResponseWriter,r *http.Request) { a.render(w,"form",map[string]any{"Title":"Pembayaran","Message":"Modul pembayaran: tanggal, metode tunai/transfer, jumlah, dan catatan. Sisa tagihan dihitung dari transaksi."}) }
func (a *App) reports(w http.ResponseWriter,r *http.Request) { a.render(w,"form",map[string]any{"Title":"Laporan Manajemen","Message":"Rencana laporan: harian, mingguan, laba bulanan, pendapatan per layanan, pelanggan langganan, cucian aktif, dan biaya servis mesin."}) }
