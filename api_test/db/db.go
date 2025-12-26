package db

import (
	
      "database/sql"
	_"github.com/mattn/go-sqlite3")

var DB *sql.DB

	func InitDB(){
	
	
		var err error
	DB, err = sql.Open("sqlite3","api.db")

	if err != nil {
		panic("could not connect to database.")
	}

	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)
    

	createTable(DB)

}

func createTable(db *sql.DB){
    createuserTable:=`
	CREATE TABLE IF NOT EXISTS user (
	id INTEGER PRIMARY KEY AUTOINCREMENT, 
	email TEXT NOT NULL unique,
	password TEXT NOT NULL);`
    
	_, err := DB.Exec(createuserTable)
    if err != nil{
		panic("could not create users table:"  )
	}
	createEventTable :=`
	CREATE TABLE IF NOT EXISTS events(
	Name TEXT NOT NULL,
	Location TEXT NOT NULL,
	DateTime  TEXT NOT NULL,
	User_id INTEGER,
	FOREIGN KEY (user_id) REFERENCES users(id)
	);`
   
	_, err = db.Exec(createEventTable)
   

	if err != nil{
		panic(" err.Error()could not create events table:" )
	}
}
