package models

type Movie struct {
	ID      string `gorm:"primaryKey;type:uuid"`
	Title   string
	Year    int
	Genre   string
	Reviews []Review `gorm:"foreignKey:MovieID"`
	Actors  []Actor  `gorm:"many2many:movie_actors;"`
}

type Review struct {
	ID      string `gorm:"primaryKey;type:uuid"`
	MovieID string `gorm:"type:uuid"`
	User    string
	Score   int
	Comment string
}

type Actor struct {
	ID     string `gorm:"primaryKey;type:uuid"`
	Name   string
	Movies []Movie `gorm:"many2many:movie_actors;"`
}

type MovieActor struct {
	MovieID string `gorm:"primaryKey;type:uuid"`
	ActorID string `gorm:"primaryKey;type:uuid"`
}
