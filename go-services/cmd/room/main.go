package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"

	"github.com/amstock/go-services/internal/room"
)

type RoomManager struct {
	mu    sync.RWMutex
	rooms map[string]*room.RoomServer
}

func NewRoomManager() *RoomManager {
	return &RoomManager{
		rooms: make(map[string]*room.RoomServer),
	}
}

func (rm *RoomManager) HandleRooms(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		rm.listRooms(w, r)
	} else if r.Method == http.MethodPost {
		rm.createRoom(w, r)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (rm *RoomManager) HandleRoom(w http.ResponseWriter, r *http.Request) {
	// Extract room ID from path
	roomID := r.URL.Path[len("/api/rooms/"):]
	
	if r.Method == http.MethodGet {
		rm.getRoom(w, r, roomID)
	} else if r.Method == http.MethodDelete {
		rm.deleteRoom(w, r, roomID)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (rm *RoomManager) listRooms(w http.ResponseWriter, r *http.Request) {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	rooms := make([]map[string]interface{}, 0, len(rm.rooms))
	for id, rs := range rm.rooms {
		rooms = append(rooms, map[string]interface{}{
			"id":          id,
			"playerCount": rs.GetPlayerCount(),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rooms)
}

func (rm *RoomManager) createRoom(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RoomID string `json:"roomId"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	rm.mu.Lock()
	defer rm.mu.Unlock()

	if _, exists := rm.rooms[req.RoomID]; exists {
		http.Error(w, "Room already exists", http.StatusConflict)
		return
	}

	rs := room.NewRoomServer(req.RoomID)
	if err := rs.Initialize(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	if err := rs.Start(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rm.rooms[req.RoomID] = rs

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"roomId": req.RoomID})
}

func (rm *RoomManager) getRoom(w http.ResponseWriter, r *http.Request, roomID string) {
	rm.mu.RLock()
	rs, exists := rm.rooms[roomID]
	rm.mu.RUnlock()

	if !exists {
		http.Error(w, "Room not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":          roomID,
		"playerCount": rs.GetPlayerCount(),
	})
}

func (rm *RoomManager) deleteRoom(w http.ResponseWriter, r *http.Request, roomID string) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	rs, exists := rm.rooms[roomID]
	if !exists {
		http.Error(w, "Room not found", http.StatusNotFound)
		return
	}

	rs.Stop()
	delete(rm.rooms, roomID)

	w.WriteHeader(http.StatusNoContent)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	roomManager := NewRoomManager()

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	http.HandleFunc("/api/rooms", roomManager.HandleRooms)
	http.HandleFunc("/api/rooms/", roomManager.HandleRoom)

	log.Printf("Room server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
