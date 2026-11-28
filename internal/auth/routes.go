package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.jetify.com/typeid/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"tulha-api/internal/infra"
)

func AuthRoutes(r *gin.RouterGroup) {
	r.POST("/register", RegisterService)
	r.POST("/login", LoginService)
}

func HouseholdRoutes(r *gin.RouterGroup) {
	r.POST("", RequireAuth(), CreateHouseholdService)
	r.POST("/join", RequireAuth(), JoinHouseholdService)
	r.GET("/me", RequireAuth(), RequireHousehold(), GetHouseholdMeService)
	r.DELETE("/me", RequireAuth(), RequireHousehold(), LeaveHouseholdService)
	r.DELETE("/members/:user_id", RequireAuth(), RequireHousehold(), RequireOwner(), RemoveMemberService)
	r.DELETE("", RequireAuth(), RequireHousehold(), RequireOwner(), DeleteHouseholdService)
}

func RegisterService(c *gin.Context) {
	var in RegisterInput
	if err := c.ShouldBindJSON(&in); err != nil {
		infra.BadRequest(c, err)
		return
	}
	if err := in.Validate(); err != nil {
		infra.BadRequest(c, err)
		return
	}

	var count int64
	if err := infra.DB.Model(&User{}).Where("email = ?", in.Email).Count(&count).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Falha ao verificar email", err)
		return
	}
	if count > 0 {
		infra.Fail(c, http.StatusConflict, "Email já cadastrado", nil)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Falha ao processar senha", err)
		return
	}
	user := User{
		TypeIDMixin:  infra.TypeIDMixin{ID: typeid.MustGenerate(infra.PrefixUser).String()},
		Email:        in.Email,
		PasswordHash: string(hash),
	}
	if err := infra.DB.Create(&user).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Falha ao criar usuário", err)
		return
	}

	token, err := GenerateToken(user.ID, "", "")
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Falha ao gerar token", err)
		return
	}
	infra.OK(c, http.StatusCreated, "Cadastro realizado com sucesso", AuthOut{
		Token: token,
		User:  UserOut{ID: user.ID, Email: user.Email},
	})
}

func LoginService(c *gin.Context) {
	var in LoginInput
	if err := c.ShouldBindJSON(&in); err != nil {
		infra.BadRequest(c, err)
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))

	var user User
	if err := infra.DB.First(&user, "email = ?", email).Error; err != nil {
		infra.Fail(c, http.StatusUnauthorized, "Credenciais inválidas", nil)
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)) != nil {
		infra.Fail(c, http.StatusUnauthorized, "Credenciais inválidas", nil)
		return
	}

	out := AuthOut{User: UserOut{ID: user.ID, Email: user.Email}}
	householdID, role := "", ""

	var m Membership
	if err := infra.DB.First(&m, "user_id = ?", user.ID).Error; err == nil {
		var h Household
		if err := infra.DB.First(&h, "id = ?", m.HouseholdID).Error; err == nil {
			householdID, role = h.ID, m.Role
			ho := HouseholdOut{ID: h.ID, Name: h.Name, Role: m.Role}
			if m.Role == RoleOwner {
				ho.InviteCode = h.InviteCode
			}
			out.Household = &ho
		}
	}

	token, err := GenerateToken(user.ID, householdID, role)
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Falha ao gerar token", err)
		return
	}
	out.Token = token
	infra.OK(c, http.StatusOK, "Login realizado com sucesso", out)
}

func CreateHouseholdService(c *gin.Context) {
	userID := c.GetString(CtxUserID)
	var in CreateHouseholdInput
	if err := c.ShouldBindJSON(&in); err != nil {
		infra.BadRequest(c, err)
		return
	}
	if err := in.Validate(); err != nil {
		infra.BadRequest(c, err)
		return
	}

	var count int64
	infra.DB.Model(&Membership{}).Where("user_id = ?", userID).Count(&count)
	if count > 0 {
		infra.Fail(c, http.StatusConflict, "Você já pertence a uma tulha", nil)
		return
	}

	var household Household
	err := infra.DB.Transaction(func(tx *gorm.DB) error {
		code := ""
		for range 5 {
			candidate, genErr := generateInviteCode()
			if genErr != nil {
				return genErr
			}
			var existing int64
			tx.Model(&Household{}).Where("invite_code = ?", candidate).Count(&existing)
			if existing == 0 {
				code = candidate
				break
			}
		}
		if code == "" {
			return errors.New("não foi possível gerar um código de convite")
		}

		household = Household{
			TypeIDMixin: infra.TypeIDMixin{ID: typeid.MustGenerate(infra.PrefixHousehold).String()},
			Name:        in.Name,
			InviteCode:  code,
			OwnerID:     userID,
		}
		if err := tx.Create(&household).Error; err != nil {
			return err
		}
		membership := Membership{
			TypeIDMixin: infra.TypeIDMixin{ID: typeid.MustGenerate(infra.PrefixMembership).String()},
			HouseholdID: household.ID,
			UserID:      userID,
			Role:        RoleOwner,
		}
		return tx.Create(&membership).Error
	})
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Falha ao criar tulha", err)
		return
	}

	token, err := GenerateToken(userID, household.ID, RoleOwner)
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Falha ao gerar token", err)
		return
	}
	infra.OK(c, http.StatusCreated, "Tulha criada com sucesso", gin.H{
		"token": token,
		"household": HouseholdOut{
			ID: household.ID, Name: household.Name, Role: RoleOwner, InviteCode: household.InviteCode,
		},
	})
}

func JoinHouseholdService(c *gin.Context) {
	userID := c.GetString(CtxUserID)
	var in JoinHouseholdInput
	if err := c.ShouldBindJSON(&in); err != nil {
		infra.BadRequest(c, err)
		return
	}
	if err := in.Validate(); err != nil {
		infra.BadRequest(c, err)
		return
	}

	var count int64
	infra.DB.Model(&Membership{}).Where("user_id = ?", userID).Count(&count)
	if count > 0 {
		infra.Fail(c, http.StatusConflict, "Você já pertence a uma tulha", nil)
		return
	}

	var household Household
	if err := infra.DB.First(&household, "invite_code = ?", in.Code).Error; err != nil {
		infra.Fail(c, http.StatusNotFound, "Código de convite inválido", nil)
		return
	}

	membership := Membership{
		TypeIDMixin: infra.TypeIDMixin{ID: typeid.MustGenerate(infra.PrefixMembership).String()},
		HouseholdID: household.ID,
		UserID:      userID,
		Role:        RoleMember,
	}
	if err := infra.DB.Create(&membership).Error; err != nil {
		infra.Fail(c, http.StatusConflict, "Não foi possível entrar na tulha", err)
		return
	}

	token, err := GenerateToken(userID, household.ID, RoleMember)
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Falha ao gerar token", err)
		return
	}
	infra.OK(c, http.StatusOK, "Você entrou na tulha", gin.H{
		"token":     token,
		"household": HouseholdOut{ID: household.ID, Name: household.Name, Role: RoleMember},
	})
}

func GetHouseholdMeService(c *gin.Context) {
	householdID := c.GetString(CtxHouseholdID)
	role := c.GetString(CtxRole)

	var household Household
	if err := infra.DB.First(&household, "id = ?", householdID).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Falha ao buscar tulha", err)
		return
	}

	var memberships []Membership
	if err := infra.DB.Where("household_id = ?", householdID).Order("created_at asc").Find(&memberships).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Falha ao buscar membros", err)
		return
	}

	members := make([]MemberOut, 0, len(memberships))
	for _, m := range memberships {
		var u User
		if err := infra.DB.First(&u, "id = ?", m.UserID).Error; err != nil {
			continue
		}
		members = append(members, MemberOut{UserID: u.ID, Email: u.Email, Role: m.Role, JoinedAt: m.CreatedAt})
	}

	out := HouseholdMeOut{ID: household.ID, Name: household.Name, Role: role, Members: members}
	if role == RoleOwner {
		out.InviteCode = household.InviteCode
	}
	infra.OK(c, http.StatusOK, "Tulha encontrada", out)
}

// LeaveHouseholdService deixa um membro comum sair da própria tulha. O dono
// não pode sair por aqui (precisa excluir a tulha, em DeleteHouseholdService),
// senão a tulha ficaria sem dono.
func LeaveHouseholdService(c *gin.Context) {
	householdID := c.GetString(CtxHouseholdID)
	userID := c.GetString(CtxUserID)
	role := c.GetString(CtxRole)

	if role == RoleOwner {
		infra.Fail(c, http.StatusBadRequest, "Dono deve excluir a tulha em vez de sair", nil)
		return
	}

	res := infra.DB.Where("household_id = ? AND user_id = ?", householdID, userID).Delete(&Membership{})
	if res.Error != nil {
		infra.Fail(c, http.StatusInternalServerError, "Falha ao sair da tulha", res.Error)
		return
	}
	if res.RowsAffected == 0 {
		infra.Fail(c, http.StatusNotFound, "Associação não encontrada", nil)
		return
	}
	infra.OK(c, http.StatusOK, "Você saiu da tulha", nil)
}

func RemoveMemberService(c *gin.Context) {
	householdID := c.GetString(CtxHouseholdID)
	ownerID := c.GetString(CtxUserID)
	targetID := c.Param("user_id")

	if targetID == ownerID {
		infra.Fail(c, http.StatusBadRequest, "Não é possível remover a si mesmo; exclua a tulha em vez disso", nil)
		return
	}

	res := infra.DB.Where("household_id = ? AND user_id = ?", householdID, targetID).Delete(&Membership{})
	if res.Error != nil {
		infra.Fail(c, http.StatusInternalServerError, "Falha ao remover membro", res.Error)
		return
	}
	if res.RowsAffected == 0 {
		infra.Fail(c, http.StatusNotFound, "Membro não encontrado nesta tulha", nil)
		return
	}
	infra.OK(c, http.StatusOK, "Membro removido", nil)
}

// DeleteHouseholdService exclui a tulha; memberships, items, list_entries e
// events caem junto via ON DELETE CASCADE (ver tags gorm dos respectivos
// campos HouseholdID).
func DeleteHouseholdService(c *gin.Context) {
	householdID := c.GetString(CtxHouseholdID)
	if err := infra.DB.Delete(&Household{}, "id = ?", householdID).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Falha ao excluir tulha", err)
		return
	}
	infra.OK(c, http.StatusOK, "Tulha excluída", nil)
}
