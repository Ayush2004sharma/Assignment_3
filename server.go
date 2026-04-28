import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func handler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)

	f, _ := os.OpenFile("data.json", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer f.Close()

	f.Write(body)
	f.Write([]byte("\n"))

	fmt.Println("Saved data")
	w.Write([]byte("OK"))
}

func main() {
	http.HandleFunc("/data", handler)
	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}