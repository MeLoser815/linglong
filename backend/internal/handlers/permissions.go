package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/meloser815/commission-site/internal/models"
	"gorm.io/gorm"
)

// MenuDef 可勾选的菜单
type MenuDef struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Path  string `json:"path"`
	Group string `json:"group"`
}

const MenuPermissions = "permissions"

// AllMenus 全部菜单（顺序与侧栏一致）
var AllMenus = []MenuDef{
	{Key: "dashboard", Label: "数据总览", Path: "/", Group: "main"},
	{Key: "merchants", Label: "供货商管理", Path: "/merchants", Group: "main"},
	{Key: "applications", Label: "入驻审核", Path: "/applications", Group: "main"},
	{Key: "agents", Label: "代理关系", Path: "/agents", Group: "main"},
	{Key: "orders", Label: "订单", Path: "/orders", Group: "main"},
	{Key: "commissions", Label: "佣金流水", Path: "/commissions", Group: "main"},
	{Key: "settlements", Label: "结算单", Path: "/settlements", Group: "main"},
	{Key: "rules", Label: "分佣规则", Path: "/rules", Group: "main"},
	{Key: "profile", Label: "个人中心", Path: "/profile", Group: "personal"},
	{Key: "agent-manage", Label: "代理管理", Path: "/agent-manage", Group: "personal"},
	{Key: "operation-logs", Label: "操作日志", Path: "/operation-logs", Group: "personal"},
	{Key: "agent-migrate", Label: "上级迁移", Path: "/agent-migrate", Group: "personal"},
	{Key: MenuPermissions, Label: "权限分配", Path: "/permissions", Group: "main"},
}

func menuLabel(key string) string {
	for _, m := range AllMenus {
		if m.Key == key {
			return m.Label
		}
	}
	return key
}

func allMenuKeys() []string {
	keys := make([]string, 0, len(AllMenus))
	for _, m := range AllMenus {
		keys = append(keys, m.Key)
	}
	return keys
}

// grantableMenu 普通用户可被开放的菜单（权限分配永不开放给普通用户）
func grantableMenu(key string) bool {
	if key == MenuPermissions {
		return false
	}
	for _, m := range AllMenus {
		if m.Key == key {
			return true
		}
	}
	return false
}

// GlobalMenus 返回全局设置中普通用户可见的菜单 key（所有普通账号共用）
func GlobalMenus(db *gorm.DB) ([]string, error) {
	var rows []models.GlobalMenuPermission
	if err := db.Find(&rows).Error; err != nil {
		return nil, err
	}
	granted := map[string]bool{}
	for _, r := range rows {
		granted[r.MenuKey] = true
	}
	out := []string{}
	for _, m := range AllMenus {
		if granted[m.Key] && grantableMenu(m.Key) {
			out = append(out, m.Key)
		}
	}
	return out, nil
}

// UserMenus 返回账号当前可见的菜单 key
// 管理员：全部；普通用户：全局设置中的菜单
func UserMenus(db *gorm.DB, user models.User) ([]string, error) {
	if user.Role == "admin" {
		return allMenuKeys(), nil
	}
	return GlobalMenus(db)
}

func hasAnyMenu(menus []string, keys []string) bool {
	for _, m := range menus {
		for _, k := range keys {
			if m == k {
				return true
			}
		}
	}
	return false
}

func ctxUserID(c *gin.Context) uint64 {
	if v, ok := c.Get("user_id"); ok {
		switch t := v.(type) {
		case uint64:
			return t
		case int:
			return uint64(t)
		case float64:
			return uint64(t)
		}
	}
	return 0
}

// RequireMenu 要求当前账号拥有任一指定菜单；管理员直接放行
func RequireMenu(db *gorm.DB, keys ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		uid := ctxUserID(c)
		var user models.User
		if err := db.First(&user, uid).Error; err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": http.StatusUnauthorized, "message": "用户不存在"})
			return
		}
		if user.Role == "admin" {
			c.Next()
			return
		}
		menus, err := UserMenus(db, user)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "读取菜单权限失败"})
			return
		}
		if !hasAnyMenu(menus, keys) {
			labels := make([]string, 0, len(keys))
			for _, k := range keys {
				labels = append(labels, "「"+menuLabel(k)+"」")
			}
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"code":    http.StatusForbidden,
				"message": "没有权限：全局设置未对普通用户开放" + strings.Join(labels, "或") + "菜单",
			})
			return
		}
		c.Next()
	}
}

type PermissionHandler struct {
	DB *gorm.DB
}

func grantableMenus() []MenuDef {
	grantable := []MenuDef{}
	for _, m := range AllMenus {
		if grantableMenu(m.Key) {
			grantable = append(grantable, m)
		}
	}
	return grantable
}

// Menus 菜单定义（管理员）
func (h *PermissionHandler) Menus(c *gin.Context) {
	OK(c, gin.H{"all": AllMenus, "grantable": grantableMenus(), "default_menus": []string{"profile"}})
}

// Global 读取普通用户共用的全局菜单设置（仅管理员）
func (h *PermissionHandler) Global(c *gin.Context) {
	menus, err := GlobalMenus(h.DB)
	if err != nil {
		Fail(c, http.StatusInternalServerError, "读取菜单权限失败")
		return
	}
	OK(c, gin.H{"menus": menus, "all": AllMenus, "grantable": grantableMenus(), "default_menus": []string{"profile"}})
}

type savePermissionsReq struct {
	Menus *[]string `json:"menus"`
}

// SaveGlobal 保存普通用户共用的全局菜单设置（仅管理员）
func (h *PermissionHandler) SaveGlobal(c *gin.Context) {
	var req savePermissionsReq
	if err := c.ShouldBindJSON(&req); err != nil || req.Menus == nil {
		Fail(c, http.StatusBadRequest, "请提交菜单列表")
		return
	}
	seen := map[string]bool{}
	menus := []string{}
	for _, raw := range *req.Menus {
		k := strings.TrimSpace(raw)
		if k == MenuPermissions {
			Fail(c, http.StatusBadRequest, "「权限分配」只能由管理员使用，不能开放给普通用户")
			return
		}
		if !grantableMenu(k) {
			Fail(c, http.StatusBadRequest, "未知菜单："+k)
			return
		}
		if !seen[k] {
			seen[k] = true
			menus = append(menus, k)
		}
	}
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("1 = 1").Delete(&models.GlobalMenuPermission{}).Error; err != nil {
			return err
		}
		for _, k := range menus {
			if err := tx.Create(&models.GlobalMenuPermission{MenuKey: k}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		Fail(c, http.StatusInternalServerError, "保存菜单权限失败")
		return
	}
	labels := []string{}
	for _, m := range AllMenus {
		if seen[m.Key] {
			labels = append(labels, m.Label)
		}
	}
	detail := "普通用户可见菜单：无"
	if len(labels) > 0 {
		detail = "普通用户可见菜单：" + strings.Join(labels, "、")
	}
	WriteOpLog(h.DB, c, "permissions", "save_global", "全局菜单设置", detail)
	saved, _ := GlobalMenus(h.DB)
	OK(c, gin.H{"menus": saved})
}
