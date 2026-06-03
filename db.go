package main

import (
	"database/sql"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Member struct {
	ID           int64  `json:"id"`
	ChildName    string `json:"child_name"`
	ParentPhone  string `json:"parent_phone"`
	Age          int    `json:"age"`
	CardType     string `json:"card_type"`
	RemainCount  int    `json:"remaining"`
	ExpiryDate   string `json:"expiry_date"`
}

type Project struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	CostCount   int    `json:"cost_count"`
	AgeRange    string `json:"age_range"`
}

type EntryRecord struct {
	ID         int64  `json:"id"`
	MemberID   int64  `json:"member_id"`
	ProjectID  int64  `json:"project_id"`
	MemberName string `json:"member_name"`
	ProjName   string `json:"project_name"`
	EntryTime  string `json:"entry_time"`
}

type TodayStat struct {
	TotalEntries int            `json:"total_entries"`
	ProjectStats []ProjectStat  `json:"project_stats"`
}

type ProjectStat struct {
	ProjectName string `json:"project_name"`
	Count       int    `json:"count"`
}

var db *sql.DB

func InitDB(dbPath string) error {
	var err error
	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS members (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		child_name TEXT NOT NULL,
		parent_phone TEXT NOT NULL,
		age INTEGER NOT NULL,
		card_type TEXT NOT NULL CHECK(card_type IN ('次卡','月卡','季卡','年卡')),
		remaining INTEGER DEFAULT 0,
		expiry_date TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS projects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		type TEXT NOT NULL CHECK(type IN ('滑梯','攀爬','蹦床','沙池','其他')),
		cost_count INTEGER DEFAULT 1,
		age_range TEXT DEFAULT ''
	);
	CREATE TABLE IF NOT EXISTS entry_records (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		member_id INTEGER NOT NULL,
		project_id INTEGER NOT NULL,
		entry_time TEXT NOT NULL,
		FOREIGN KEY(member_id) REFERENCES members(id),
		FOREIGN KEY(project_id) REFERENCES projects(id)
	);
	`
	_, err = db.Exec(schema)
	return err
}

func CreateMember(m *Member) (int64, error) {
	res, err := db.Exec(
		"INSERT INTO members(child_name,parent_phone,age,card_type,remaining,expiry_date) VALUES(?,?,?,?,?,?)",
		m.ChildName, m.ParentPhone, m.Age, m.CardType, m.RemainCount, m.ExpiryDate,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func ListMembers() ([]Member, error) {
	rows, err := db.Query("SELECT id,child_name,parent_phone,age,card_type,remaining,expiry_date FROM members ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Member
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.ID, &m.ChildName, &m.ParentPhone, &m.Age, &m.CardType, &m.RemainCount, &m.ExpiryDate); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, nil
}

func UpdateMember(m *Member) error {
	_, err := db.Exec(
		"UPDATE members SET child_name=?,parent_phone=?,age=?,card_type=?,remaining=?,expiry_date=? WHERE id=?",
		m.ChildName, m.ParentPhone, m.Age, m.CardType, m.RemainCount, m.ExpiryDate, m.ID,
	)
	return err
}

func DeleteMember(id int64) error {
	_, err := db.Exec("DELETE FROM members WHERE id=?", id)
	return err
}

func GetMember(id int64) (*Member, error) {
	var m Member
	err := db.QueryRow("SELECT id,child_name,parent_phone,age,card_type,remaining,expiry_date FROM members WHERE id=?", id).
		Scan(&m.ID, &m.ChildName, &m.ParentPhone, &m.Age, &m.CardType, &m.RemainCount, &m.ExpiryDate)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func CreateProject(p *Project) (int64, error) {
	res, err := db.Exec("INSERT INTO projects(name,type,cost_count,age_range) VALUES(?,?,?,?)",
		p.Name, p.Type, p.CostCount, p.AgeRange)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func ListProjects() ([]Project, error) {
	rows, err := db.Query("SELECT id,name,type,cost_count,age_range FROM projects ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Project
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.CostCount, &p.AgeRange); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}

func UpdateProject(p *Project) error {
	_, err := db.Exec("UPDATE projects SET name=?,type=?,cost_count=?,age_range=? WHERE id=?",
		p.Name, p.Type, p.CostCount, p.AgeRange, p.ID)
	return err
}

func DeleteProject(id int64) error {
	_, err := db.Exec("DELETE FROM projects WHERE id=?", id)
	return err
}

func GetProject(id int64) (*Project, error) {
	var p Project
	err := db.QueryRow("SELECT id,name,type,cost_count,age_range FROM projects WHERE id=?", id).
		Scan(&p.ID, &p.Name, &p.Type, &p.CostCount, &p.AgeRange)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func CreateEntryRecord(memberID, projectID int64) error {
	_, err := db.Exec("INSERT INTO entry_records(member_id,project_id,entry_time) VALUES(?,?,?)",
		memberID, projectID, time.Now().Format("2006-01-02 15:04:05"))
	return err
}

func DeductMemberCount(id int64, count int) (int64, error) {
	res, err := db.Exec("UPDATE members SET remaining=remaining-? WHERE id=? AND remaining>=?", count, id, count)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func ListTodayEntries() ([]EntryRecord, error) {
	today := time.Now().Format("2006-01-02")
	rows, err := db.Query(
		`SELECT e.id, e.member_id, e.project_id, m.child_name, p.name, e.entry_time
		 FROM entry_records e
		 JOIN members m ON e.member_id=m.id
		 JOIN projects p ON e.project_id=p.id
		 WHERE e.entry_time LIKE ?
		 ORDER BY e.entry_time DESC`, today+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []EntryRecord
	for rows.Next() {
		var r EntryRecord
		if err := rows.Scan(&r.ID, &r.MemberID, &r.ProjectID, &r.MemberName, &r.ProjName, &r.EntryTime); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, nil
}

func GetTodayStats() (*TodayStat, error) {
	today := time.Now().Format("2006-01-02")
	var total int
	err := db.QueryRow("SELECT COUNT(*) FROM entry_records WHERE entry_time LIKE ?", today+"%").Scan(&total)
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(
		`SELECT p.name, COUNT(*) as cnt
		 FROM entry_records e
		 JOIN projects p ON e.project_id=p.id
		 WHERE e.entry_time LIKE ?
		 GROUP BY e.project_id, p.name
		 ORDER BY cnt DESC`, today+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ps []ProjectStat
	for rows.Next() {
		var s ProjectStat
		if err := rows.Scan(&s.ProjectName, &s.Count); err != nil {
			return nil, err
		}
		ps = append(ps, s)
	}

	return &TodayStat{TotalEntries: total, ProjectStats: ps}, nil
}

func GetExpiringMembers() ([]Member, error) {
	now := time.Now()
	deadline := now.Add(7 * 24 * time.Hour).Format("2006-01-02")
	todayStr := now.Format("2006-01-02")

	rows, err := db.Query(
		"SELECT id,child_name,parent_phone,age,card_type,remaining,expiry_date FROM members WHERE expiry_date<=? AND expiry_date>=? ORDER BY expiry_date ASC",
		deadline, todayStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Member
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.ID, &m.ChildName, &m.ParentPhone, &m.Age, &m.CardType, &m.RemainCount, &m.ExpiryDate); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, nil
}
