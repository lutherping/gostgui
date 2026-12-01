package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"GOST-Manager/backend/database"
	"GOST-Manager/backend/engine"
	"GOST-Manager/backend/models"
	"GOST-Manager/backend/security"
	"GOST-Manager/backend/utils"
)

// GovernanceService manages all GOST v3 named governance resources (authers, admissions, bypasses, resolvers, hosts, ingresses, routers, limiters, quotas, caches, recorders, plugins) and TLS certificates.
type GovernanceService struct{}

func NewGovernanceService() *GovernanceService {
	return &GovernanceService{}
}

// GetGovernanceList returns all saved governance resources (optionally filtered by kind) enriched with live quota usage.
func (s *GovernanceService) GetGovernanceList(kind string) ([]models.GovernanceDTO, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}

	var rows []models.GovernanceResource
	q := db.Order("kind ASC, id DESC")
	if strings.TrimSpace(kind) != "" {
		q = q.Where("kind = ?", strings.ToLower(strings.TrimSpace(kind)))
	}
	if err := q.Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("查询治理组件列表失败: %w", err)
	}

	liveQuotas := engine.GetGostManager().GetQuotaRuntimeMap()

	out := make([]models.GovernanceDTO, 0, len(rows))
	for _, r := range rows {
		var qs *models.QuotaRuntimeStatus
		if r.Kind == models.GovKindQuota {
			if st, ok := liveQuotas[r.Name]; ok {
				cp := st
				qs = &cp
			}
		}
		out = append(out, models.GovernanceDTO{
			ID:          r.ID,
			Kind:        r.Kind,
			Name:        r.Name,
			Description: r.Description,
			Enabled:     r.Enabled,
			ConfigJSON:  r.ConfigJSON,
			QuotaStatus: qs,
			CreatedAt:   r.CreatedAt,
			UpdatedAt:   r.UpdatedAt,
		})
	}
	return out, nil
}

// SaveGovernance creates or updates a GovernanceResource after validating JSON syntax.
func (s *GovernanceService) SaveGovernance(input models.GovernanceInput) (*models.GovernanceDTO, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}

	kind := strings.ToLower(strings.TrimSpace(input.Kind))
	name := strings.TrimSpace(input.Name)
	if kind == "" || name == "" {
		return nil, errors.New("组件类型与名称不能为空")
	}

	cfgStr := strings.TrimSpace(input.ConfigJSON)
	if cfgStr == "" {
		cfgStr = "{}"
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(cfgStr), &parsed); err != nil {
		return nil, fmt.Errorf("组件配置 JSON 格式错误: %w", err)
	}

	if input.ID == 0 {
		var dup int64
		db.Model(&models.GovernanceResource{}).Where("kind = ? AND name = ?", kind, name).Count(&dup)
		if dup > 0 {
			return nil, fmt.Errorf("同类型下已存在名为 [%s] 的组件", name)
		}
		rec := models.GovernanceResource{
			Kind:        kind,
			Name:        name,
			Description: strings.TrimSpace(input.Description),
			Enabled:     input.Enabled,
			ConfigJSON:  cfgStr,
		}
		if err := db.Create(&rec).Error; err != nil {
			return nil, err
		}
		utils.GetLogger().Infof("新增治理组件 [%s/%s]", kind, name)
		return s.getGovernanceByID(rec.ID)
	}

	var existing models.GovernanceResource
	if err := db.First(&existing, input.ID).Error; err != nil {
		return nil, fmt.Errorf("治理组件不存在 (ID=%d)", input.ID)
	}
	var dup int64
	db.Model(&models.GovernanceResource{}).Where("kind = ? AND name = ? AND id <> ?", kind, name, input.ID).Count(&dup)
	if dup > 0 {
		return nil, fmt.Errorf("同类型下已存在名为 [%s] 的其他组件", name)
	}

	existing.Kind = kind
	existing.Name = name
	existing.Description = strings.TrimSpace(input.Description)
	existing.Enabled = input.Enabled
	existing.ConfigJSON = cfgStr

	if err := db.Save(&existing).Error; err != nil {
		return nil, err
	}
	utils.GetLogger().Infof("已更新治理组件 [%s/%s]", kind, name)
	return s.getGovernanceByID(existing.ID)
}

// ToggleGovernance toggles the Enabled flag of a GovernanceResource.
func (s *GovernanceService) ToggleGovernance(id uint, enabled bool) (*models.GovernanceDTO, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}
	if err := db.Model(&models.GovernanceResource{}).Where("id = ?", id).Update("enabled", enabled).Error; err != nil {
		return nil, err
	}
	return s.getGovernanceByID(id)
}

// DeleteGovernance removes a GovernanceResource.
func (s *GovernanceService) DeleteGovernance(id uint) error {
	db := database.GetDB()
	if db == nil {
		return errors.New("数据库未初始化")
	}
	return db.Delete(&models.GovernanceResource{}, id).Error
}

// GetEnabledGovernanceModels returns all enabled GovernanceResource rows for unified engine config compilation.
func (s *GovernanceService) GetEnabledGovernanceModels() ([]models.GovernanceResource, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}
	var rows []models.GovernanceResource
	if err := db.Where("enabled = ?", true).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (s *GovernanceService) getGovernanceByID(id uint) (*models.GovernanceDTO, error) {
	all, err := s.GetGovernanceList("")
	if err != nil {
		return nil, err
	}
	for i := range all {
		if all[i].ID == id {
			return &all[i], nil
		}
	}
	return nil, fmt.Errorf("组件不存在 (ID=%d)", id)
}

// ============================================================================
// TLS Certificate Management (1-Click Self-Signed Generation & PEM Import)
// ============================================================================

func (s *GovernanceService) GetCertificates() ([]models.TLSCertificate, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}
	var certs []models.TLSCertificate
	if err := db.Order("id DESC").Find(&certs).Error; err != nil {
		return nil, err
	}
	return certs, nil
}

func (s *GovernanceService) GetCertificateMap() (map[uint]models.TLSCertificate, error) {
	certs, err := s.GetCertificates()
	if err != nil {
		return nil, err
	}
	m := make(map[uint]models.TLSCertificate, len(certs))
	for _, c := range certs {
		m[c.ID] = c
	}
	return m, nil
}

func (s *GovernanceService) GenerateCertificate(req models.GenerateCertRequest) (*models.TLSCertificate, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = "默认自签证书-" + strings.TrimSpace(req.CommonName)
	}
	var dup int64
	db.Model(&models.TLSCertificate{}).Where("name = ?", name).Count(&dup)
	if dup > 0 {
		return nil, fmt.Errorf("证书名称 [%s] 已存在", name)
	}

	pair, err := security.GenerateSelfSignedCert(name, security.CertGenerateOptions{
		CommonName:   req.CommonName,
		Organization: req.Organization,
		DNSNames:     req.DNSNames,
		IPAddresses:  req.IPAddresses,
		ValidDays:    req.ValidDays,
		IsCA:         req.IsCA,
		KeyType:      req.KeyType,
	})
	if err != nil {
		return nil, err
	}

	rec := models.TLSCertificate{
		Name:        name,
		CommonName:  pair.CommonName,
		SANs:        pair.SANs,
		IsCA:        pair.IsCA,
		CertFile:    pair.CertFile,
		KeyFile:     pair.KeyFile,
		Fingerprint: pair.Fingerprint,
		NotBefore:   pair.NotBefore,
		NotAfter:    pair.NotAfter,
		Remark:      strings.TrimSpace(req.Remark),
	}
	if err := db.Create(&rec).Error; err != nil {
		_ = os.Remove(pair.CertFile)
		_ = os.Remove(pair.KeyFile)
		return nil, err
	}

	utils.GetLogger().Infof("已生成 TLS 证书 [%s] (CN=%s, 指纹=%s)", rec.Name, rec.CommonName, rec.Fingerprint)
	return &rec, nil
}

func (s *GovernanceService) ImportCertificate(req models.ImportCertRequest) (*models.TLSCertificate, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("请输入证书名称")
	}
	var dup int64
	db.Model(&models.TLSCertificate{}).Where("name = ?", name).Count(&dup)
	if dup > 0 {
		return nil, fmt.Errorf("证书名称 [%s] 已存在", name)
	}

	pair, err := security.WriteCertPairFiles(name, req.CertPEM, req.KeyPEM)
	if err != nil {
		return nil, err
	}

	rec := models.TLSCertificate{
		Name:        name,
		CommonName:  pair.CommonName,
		SANs:        pair.SANs,
		IsCA:        pair.IsCA,
		CertFile:    pair.CertFile,
		KeyFile:     pair.KeyFile,
		Fingerprint: pair.Fingerprint,
		NotBefore:   pair.NotBefore,
		NotAfter:    pair.NotAfter,
		Remark:      strings.TrimSpace(req.Remark),
	}
	if err := db.Create(&rec).Error; err != nil {
		_ = os.Remove(pair.CertFile)
		_ = os.Remove(pair.KeyFile)
		return nil, err
	}
	utils.GetLogger().Infof("已导入外部 TLS 证书 [%s] (CN=%s)", rec.Name, rec.CommonName)
	return &rec, nil
}

func (s *GovernanceService) DeleteCertificate(id uint) error {
	db := database.GetDB()
	if db == nil {
		return errors.New("数据库未初始化")
	}
	var cert models.TLSCertificate
	if err := db.First(&cert, id).Error; err != nil {
		return fmt.Errorf("证书不存在 (ID=%d)", id)
	}
	_ = os.Remove(cert.CertFile)
	_ = os.Remove(cert.KeyFile)
	return db.Delete(&models.TLSCertificate{}, id).Error
}
