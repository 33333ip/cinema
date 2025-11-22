package main
import (
	"fmt"
 	"github.com/33333ip/cinema/movie"
 	"github.com/33333ip/cinema/ticket"
)

func main(){
	movieName := movie.FindName("tt4154796")
	fmt.Println(movieName)
	movie.Review(movieName,8.4)
	ticket.BuyTicket(movieName)
}