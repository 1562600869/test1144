package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var validCardTypes = map[string]bool{
	"次卡": true,
	"月卡": true,
	"季卡": true,
	"年卡": true,
}

var validProjectTypes = map[string]bool{
	"滑梯": true,
	"攀爬": true,
	"蹦床": true,
	"沙池": true,
	"其他": true,
}

func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func handleMembers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := ListMembers()
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, list)

	case http.MethodPost:
		var m Member
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}
		if m.ChildName == "" || m.ParentPhone == "" || m.CardType == "" || m.ExpiryDate == "" {
			writeError(w, 400, "必填字段不能为空")
			return
		}
		if !validCardTypes[m.CardType] {
			writeError(w, 400, "无效会员卡类型，可选值：次卡、月卡、季卡、年卡")
			return
		}
		id, err := CreateMember(&m)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		m.ID = id
		writeJSON(w, 201, m)

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleMemberByID(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, 400, "无效ID")
		return
	}

	switch r.Method {
	case http.MethodGet:
		m, err := GetMember(id)
		if err != nil {
			writeError(w, 404, "会员不存在")
			return
		}
		writeJSON(w, 200, m)

	case http.MethodPut:
		var m Member
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}
		if !validCardTypes[m.CardType] {
			writeError(w, 400, "无效会员卡类型，可选值：次卡、月卡、季卡、年卡")
			return
		}
		m.ID = id
		if err := UpdateMember(&m); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, m)

	case http.MethodDelete:
		if err := DeleteMember(id); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]string{"message": "已删除"})

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleProjects(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := ListProjects()
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, list)

	case http.MethodPost:
		var p Project
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}
		if p.Name == "" || p.Type == "" {
			writeError(w, 400, "必填字段不能为空")
			return
		}
		if !validProjectTypes[p.Type] {
			writeError(w, 400, "无效项目类型，可选值：滑梯、攀爬、蹦床、沙池、其他")
			return
		}
		id, err := CreateProject(&p)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		p.ID = id
		writeJSON(w, 201, p)

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleProjectByID(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, 400, "无效ID")
		return
	}

	switch r.Method {
	case http.MethodGet:
		p, err := GetProject(id)
		if err != nil {
			writeError(w, 404, "项目不存在")
			return
		}
		writeJSON(w, 200, p)

	case http.MethodPut:
		var p Project
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}
		if !validProjectTypes[p.Type] {
			writeError(w, 400, "无效项目类型，可选值：滑梯、攀爬、蹦床、沙池、其他")
			return
		}
		p.ID = id
		if err := UpdateProject(&p); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, p)

	case http.MethodDelete:
		if err := DeleteProject(id); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]string{"message": "已删除"})

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleEntry(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "方法不允许")
		return
	}

	var req struct {
		MemberID  int64 `json:"member_id"`
		ProjectID int64 `json:"project_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "请求格式错误")
		return
	}

	member, err := GetMember(req.MemberID)
	if err != nil {
		writeError(w, 404, "会员不存在")
		return
	}

	project, err := GetProject(req.ProjectID)
	if err != nil {
		writeError(w, 404, "项目不存在")
		return
	}

	now := time.Now()
	today := now.Format("2006-01-02")
	if member.ExpiryDate < today {
		writeError(w, 400, "会员卡已过期")
		return
	}

	switch member.CardType {
	case "次卡":
		affected, err := DeductMemberCount(member.ID, project.CostCount)
		if err != nil {
			writeError(w, 500, "扣次数失败")
			return
		}
		if affected == 0 {
			writeError(w, 400, "剩余次数不足")
			return
		}
	default:
	}

	if err := CreateEntryRecord(member.ID, project.ID); err != nil {
		writeError(w, 500, "记录入场失败")
		return
	}

	writeJSON(w, 200, map[string]string{
		"message": "入场成功",
		"member":  member.ChildName,
		"project": project.Name,
	})
}

func handleTodayEntries(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "方法不允许")
		return
	}
	list, err := ListTodayEntries()
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, list)
}

func handleTodayStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "方法不允许")
		return
	}
	stat, err := GetTodayStats()
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, stat)
}

func handleExpiring(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "方法不允许")
		return
	}
	list, err := GetExpiringMembers()
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, list)
}

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/members", func(w http.ResponseWriter, r *http.Request) {
		handleMembers(w, r)
	})
	mux.HandleFunc("/api/members/", func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/api/members/")
		if idStr == "" {
			handleMembers(w, r)
			return
		}
		handleMemberByID(w, r, idStr)
	})
	mux.HandleFunc("/api/projects", func(w http.ResponseWriter, r *http.Request) {
		handleProjects(w, r)
	})
	mux.HandleFunc("/api/projects/", func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/api/projects/")
		if idStr == "" {
			handleProjects(w, r)
			return
		}
		handleProjectByID(w, r, idStr)
	})
	mux.HandleFunc("/api/entry", handleEntry)
	mux.HandleFunc("/api/today/entries", handleTodayEntries)
	mux.HandleFunc("/api/today/stats", handleTodayStats)
	mux.HandleFunc("/api/expiring", handleExpiring)
}
