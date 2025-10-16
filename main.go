package main

import (
	"github.com/alejandroibarra11/learn-tracker/cmd/track"
	_ "modernc.org/sqlite"
)

func main() {
	// db, err := database.InitDB()
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println("Database initialized successfully")
	// defer db.Close()

	// db.StartSession("Learn Go", "Learning Go")

	// time.Sleep(1 * time.Second)

	// s, _ := db.StopLastSession()
	// fmt.Printf("✅ Sesión terminada: %s (%v)\n", s.Topic, s.EndAt.Sub(s.StartAt))

	// sessions, _ := db.GetAllSessions()
	// fmt.Println("Sessions:")
	// for _, session := range sessions {
	// 	fmt.Printf("- %s (%v)\n", session.Topic, session.EndAt.Sub(session.StartAt))
	// }

	// stats, _ := db.GetWeeklySummary()
	// fmt.Println("\n📊 Resumen semanal:")
	// for topic, dur := range stats {
	// 	fmt.Printf("- %-10s %s\n", topic, dur.Round(time.Minute))
	// }

	if err := track.Execute(); err != nil {
		panic(err)
	}

}
