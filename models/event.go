package models

import ("time"
  
    	"example.com/pro_ject/api_test/db"

)

type Event struct {
    ID          int64     `json:"id"`
    Name        string    `json:"name" binding:"required"`
    Description string    `json:"description" binding:"required"`
    Location    string    `json:"location" binding:"required"`
    DateTime    time.Time `json:"datetime" binding:"required"`
    UserID      int       `json:"user_id"`
}

var events = []Event{}
 
func (e *Event) Save() error{
	query:= `INSERT INTO  Event(Name,Description, Location,Datetime,User_id)
	VALUES (?,?,?,?,?)`
	stmt, err := db.DB.Prepare(query)

	if err != nil{
		return err
	}
	defer stmt.Close()
	result, err := 
    stmt.Exec( e.Name, e.DateTime,  e.Description, e.UserID)
	
	if err != nil{
		return err
	}

	id,err := result.LastInsertId()
	e.ID = id 
	return err

}


func GetAllEvents()([]Event, error){
	query := "select *FROM events "
	rows,err := db.DB.Query(query)
	if err != nil{
		return nil, err 
	}
	defer rows.Close()

	

	for rows.Next() {
		var event Event
		err :=rows.Scan(&event.UserID, &event.Name, &event.Description, &event.Location,&event.DateTime)

		if err != nil{
			return nil,err 
		}
        
		events = append(events, event)


	}    
	return events,nil
}

func GetEventbyID(id int64)(*Event, error){
	query := "select *FROM events WHERE id = ?"
	row := db.DB.QueryRow(query, id)

	var event Event
	err := row.Scan(&event.ID,&event.Description,&event.Location,&event.DateTime)
    if err != nil{
		return nil, err 
	}
	return  &event, nil
}


func(event Event) Update() error{
	query :=`
	
	UPDATE events

	SET name= ?, decription=?, datatime=?
	WHERE id = ?
`
stmt, err := db.DB.Prepare(query)

if err != nil{
	return err
}
  defer stmt.Close()

  _, err =stmt.Exec(event.Name,event.ID,event.DateTime,event.Description)
  return err
}

func (event Event) Delete() error{
	query := "DELETE FROM events WHERE id = ?"
	stmt, err := db.DB.Prepare(query)
    
	if err != nil{
		return err 
	}

	defer stmt.Close()
	_, err = stmt.Exec(event.ID)
	return err

}



