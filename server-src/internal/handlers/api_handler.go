package handlers

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"qyzb-server/internal/middleware"
	"qyzb-server/internal/services"
)

type APIHandler struct {
	userService    *services.UserService
	roomService    *services.RoomService
	messageService *services.MessageService
	settingService *services.SettingService
}

func NewAPIHandler() *APIHandler {
	return &APIHandler{
		userService:    services.NewUserService(),
		roomService:    services.NewRoomService(),
		messageService: services.NewMessageService(),
		settingService: services.NewSettingService(),
	}
}

func (h *APIHandler) GetUserInfo(c *gin.Context) {
	userID := middleware.GetUserID(c)
	user, err := h.userService.GetByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "用户不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    user,
	})
}

func (h *APIHandler) GetRooms(c *gin.Context) {
	rooms, err := h.roomService.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    rooms,
	})
}

func (h *APIHandler) GetMessages(c *gin.Context) {
	idStr := c.Param("id")
	roomID, _ := strconv.Atoi(idStr)
	messages, err := h.messageService.GetByRoomID(uint(roomID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    messages,
	})
}

func (h *APIHandler) GetLatestMessages(c *gin.Context) {
	idStr := c.Param("id")
	roomID, _ := strconv.Atoi(idStr)
	limitStr := c.DefaultQuery("limit", "50")
	limit, _ := strconv.Atoi(limitStr)
	if limit <= 0 {
		limit = 50
	}
	log.Printf("[API] GetLatestMessages: roomID=%s, limit=%s, path=%s", idStr, limitStr, c.Request.URL.Path)
	messages, err := h.messageService.GetLatest(uint(roomID), limit)
	if err != nil {
		log.Printf("[API] GetLatestMessages 错误: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	log.Printf("[API] GetLatestMessages 成功: %d 条消息", len(messages))
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    messages,
	})
}

func (h *APIHandler) GetUsers(c *gin.Context) {
	users, err := h.userService.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    users,
	})
}

func (h *APIHandler) CreateUser(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *APIHandler) UpdateUser(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *APIHandler) DeleteUser(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *APIHandler) CreateRoom(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *APIHandler) UpdateRoom(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *APIHandler) DeleteRoom(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *APIHandler) ClearRoomMessages(c *gin.Context) {
	idStr := c.Param("id")
	roomID, _ := strconv.Atoi(idStr)
	h.messageService.ClearByRoomID(uint(roomID))
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *APIHandler) GetSettings(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"appName":   h.settingService.GetAppName(),
			"copyright": h.settingService.GetCopyright(),
		},
	})
}

func (h *APIHandler) GetPublicSettings(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"appName":   h.settingService.GetAppName(),
			"copyright": h.settingService.GetCopyright(),
		},
	})
}

// UploadRoomImages 上传房间图片消息（1~10张），返回图片相对 URL 列表
func (h *APIHandler) UploadRoomImages(c *gin.Context) {
	roomID, _ := strconv.Atoi(c.Param("id"))
	if roomID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "房间参数错误"})
		return
	}

	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "请求格式错误"})
		return
	}
	files := form.File["images"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "请选择要上传的图片"})
		return
	}
	if len(files) > 10 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "最多上传 10 张图片"})
		return
	}

	uploadDir := filepath.Join(getUploadDir(), "room_images")
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "上传目录创建失败"})
		return
	}

	const maxSize = 5 * 1024 * 1024
	allowedExt := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}

	urls := make([]string, 0, len(files))
	for _, file := range files {
		ext := strings.ToLower(filepath.Ext(file.Filename))
		if !allowedExt[ext] {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "仅支持 jpg、png、gif、webp 格式的图片"})
			return
		}
		if file.Size > maxSize {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "单张图片大小不能超过 5MB"})
			return
		}

		// 读取文件头做魔数校验，防止伪造扩展名
		src, err := file.Open()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "文件读取失败"})
			return
		}
		header := make([]byte, 12)
		n, _ := io.ReadFull(src, header)
		src.Close()
		if n < 12 || !isImageHeader(header[:n], ext) {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "图片内容无效"})
			return
		}

		fileName := fmt.Sprintf("room_%d_%d_%d%s", roomID, time.Now().UnixNano(), rand.Intn(10000), ext)
		filePath := filepath.Join(uploadDir, fileName)
		if err := c.SaveUploadedFile(file, filePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "图片保存失败"})
			return
		}
		urls = append(urls, "/uploads/room_images/"+fileName)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    urls,
	})
}

// isImageHeader 按扩展名校验图片魔数头
func isImageHeader(header []byte, ext string) bool {
	switch ext {
	case ".jpg", ".jpeg":
		return len(header) >= 3 && header[0] == 0xFF && header[1] == 0xD8 && header[2] == 0xFF
	case ".png":
		return len(header) >= 8 && bytes.Equal(header[:8], []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A})
	case ".gif":
		return len(header) >= 6 && (bytes.Equal(header[:6], []byte("GIF89a")) || bytes.Equal(header[:6], []byte("GIF87a")))
	case ".webp":
		return len(header) >= 12 && bytes.Equal(header[:4], []byte("RIFF")) && bytes.Equal(header[8:12], []byte("WEBP"))
	}
	return false
}
