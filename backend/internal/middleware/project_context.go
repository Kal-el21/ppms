package middleware

import (
	"net/http"
	"strconv"

	projectrepo "github.com/Kal-el21/backend/internal/domain/project/repository"
	apperrors "github.com/Kal-el21/backend/internal/shared/errors"
	"github.com/Kal-el21/backend/internal/shared/response"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ProjectContextMiddleware memvalidasi project membership dan project role,
// lalu inject project_id dan project_role ke context.
// ADMIN bypass: tetap lolos walau bukan member project.
// Project yang tidak ada atau sudah dihapus dibalas 404, termasuk untuk ADMIN.
func ProjectContextMiddleware(db *gorm.DB, memberRepo projectrepo.MemberRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		projectIDStr := c.Param("id")
		if projectIDStr == "" {
			projectIDStr = c.Param("projectId")
		}

		projectID, err := strconv.ParseUint(projectIDStr, 10, 64)
		if err != nil {
			response.Error(c, apperrors.New(apperrors.ErrValidation, "invalid project id"))
			c.AbortWithStatus(http.StatusBadRequest)
			return
		}

		var aktif int64
		if err := db.Table("projects").Where("id = ? AND deleted_at IS NULL", projectID).Count(&aktif).Error; err != nil {
			response.Error(c, err)
			c.Abort()
			return
		}
		if aktif == 0 {
			response.Error(c, apperrors.New(apperrors.ErrNotFound, "project not found"))
			c.Abort()
			return
		}

		systemRole, _ := c.Get("system_role")
		userID := c.GetUint64("user_id")

		c.Set("project_id", projectID)

		// Admin bypass (Permission Evaluation Order #1)
		if systemRole == "ADMIN" {
			c.Set("project_role", "ADMIN_OVERRIDE")
			c.Next()
			return
		}

		member, err := memberRepo.FindByProjectAndUser(projectID, userID)
		if err != nil {
			response.Error(c, apperrors.New(apperrors.ErrNotProjectMember, "you are not an active member of this project"))
			c.AbortWithStatus(http.StatusForbidden)
			return
		}

		// VIEWER hanya membaca, apa pun role-nya di project. Role aslinya tetap
		// tersimpan, jadi haknya kembali kalau akunnya menjadi USER lagi.
		projectRole := string(member.ProjectRole)
		if systemRole == "VIEWER" {
			projectRole = "OBSERVER"
		}

		c.Set("project_role", projectRole)
		c.Set("project_member_id", member.ID)

		c.Next()
	}
}

// ObjekMilikProject memastikan objek di parameter URL (mis. :milestoneId)
// benar-benar milik project :id. Dipasang setelah ProjectContextMiddleware.
// Objek milik project lain dibalas 404, sama seperti objek yang tidak ada.
// Berlaku juga untuk ADMIN.
//
// project_id dibaca langsung dari tabel, termasuk baris yang sudah
// di-soft-delete, supaya objek terhapus milik project lain tetap ditolak.
// ID yang sama sekali tidak ada diteruskan agar pemeriksaan peran tetap jalan
// lebih dulu dan handler yang membalas 404.
func ObjekMilikProject(db *gorm.DB, tabel, param string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param(param), 10, 64)
		if err != nil {
			response.Error(c, apperrors.New(apperrors.ErrValidation, "invalid "+param))
			c.Abort()
			return
		}
		var projectIDs []uint64
		if err := db.Table(tabel).Where("id = ?", id).Pluck("project_id", &projectIDs).Error; err != nil {
			response.Error(c, err)
			c.Abort()
			return
		}
		if len(projectIDs) > 0 && projectIDs[0] != c.GetUint64("project_id") {
			response.Error(c, apperrors.New(apperrors.ErrNotFound, "resource not found"))
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireProjectRole memvalidasi project_role dari context yang sudah di-set
// oleh ProjectContextMiddleware. ADMIN_OVERRIDE selalu lolos.
func RequireProjectRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("project_role")
		if !exists {
			response.Error(c, apperrors.New(apperrors.ErrUnauthorized, "project context not resolved"))
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		roleStr := role.(string)

		if roleStr == "ADMIN_OVERRIDE" {
			c.Next()
			return
		}

		for _, allowed := range allowedRoles {
			if roleStr == allowed {
				c.Next()
				return
			}
		}

		response.Error(c, apperrors.New(apperrors.ErrInsufficientProjectRole, "insufficient project role permission"))
		c.AbortWithStatus(http.StatusForbidden)
	}
}
