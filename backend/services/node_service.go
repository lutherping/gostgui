package services

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"GOST-Manager/backend/database"
	"GOST-Manager/backend/engine"
	"GOST-Manager/backend/models"
	"GOST-Manager/backend/security"
	"GOST-Manager/backend/utils"

	"gorm.io/gorm"
)

// NodeService manages CRUD, URI share-link import, and DPAPI credential encryption for all GOST outbound nodes.
type NodeService struct{}

func NewNodeService() *NodeService {
	return &NodeService{}
}

// GetNodes returns all saved nodes as safe DTOs without exposing raw passwords or SSH keys.
func (s *NodeService) GetNodes() ([]models.NodeDTO, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}

	var nodes []models.Node
	if err := db.Order("id DESC").Find(&nodes).Error; err != nil {
		return nil, fmt.Errorf("查询节点列表失败: %w", err)
	}

	dtos := make([]models.NodeDTO, 0, len(nodes))
	for i := range nodes {
		dtos = append(dtos, nodes[i].ToDTO())
	}
	return dtos, nil
}

// AddNode validates input, encrypts secrets using Windows DPAPI, and persists the node.
func (s *NodeService) AddNode(input models.NodeInput) (*models.NodeDTO, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}

	if err := validateNodeInput(&input, true); err != nil {
		return nil, err
	}

	encPass, err := security.EncryptString(input.Password)
	if err != nil {
		return nil, fmt.Errorf("加密节点密码失败: %w", err)
	}
	encPrivKey, err := security.EncryptString(input.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("加密 SSH 私钥失败: %w", err)
	}
	encPassphrase, err := security.EncryptString(input.Passphrase)
	if err != nil {
		return nil, fmt.Errorf("加密私钥口令失败: %w", err)
	}

	sshMode := strings.TrimSpace(input.SSHMode)
	if sshMode == "" {
		sshMode = models.SSHModeOpenSSH
	}
	network := strings.TrimSpace(input.Network)
	if network == "" {
		network = "tcp"
	}

	node := models.Node{
		Name:              strings.TrimSpace(input.Name),
		Protocol:          normalizeProtocol(input.Protocol),
		ConnectorType:     strings.ToLower(strings.TrimSpace(input.ConnectorType)),
		DialerType:        strings.ToLower(strings.TrimSpace(input.DialerType)),
		SSHMode:           sshMode,
		Host:              strings.TrimSpace(input.Host),
		Port:              input.Port,
		Network:           network,
		Username:          strings.TrimSpace(input.Username),
		Cipher:            strings.TrimSpace(input.Cipher),
		Credential:        encPass,
		PrivateKey:        encPrivKey,
		Passphrase:        encPassphrase,
		HostKey:           strings.TrimSpace(input.HostKey),
		TLSServerName:     strings.TrimSpace(input.TLSServerName),
		SkipVerify:        input.SkipVerify,
		TLSALPN:           strings.TrimSpace(input.TLSALPN),
		CertID:            input.CertID,
		TLSCertFile:       strings.TrimSpace(input.TLSCertFile),
		TLSKeyFile:        strings.TrimSpace(input.TLSKeyFile),
		TLSCAFile:         strings.TrimSpace(input.TLSCAFile),
		UTLSFingerprint:   strings.TrimSpace(input.UTLSFingerprint),
		TransportPath:     strings.TrimSpace(input.TransportPath),
		TransportHost:     strings.TrimSpace(input.TransportHost),
		TunnelID:          strings.TrimSpace(input.TunnelID),
		Bypass:            strings.TrimSpace(input.Bypass),
		Resolver:          strings.TrimSpace(input.Resolver),
		Hosts:             strings.TrimSpace(input.Hosts),
		MatcherRule:       strings.TrimSpace(input.MatcherRule),
		MatcherPriority:   input.MatcherPriority,
		ProbeJSON:         strings.TrimSpace(input.ProbeJSON),
		HTTPRewriteJSON:   strings.TrimSpace(input.HTTPRewriteJSON),
		ExtraMetadataJSON: strings.TrimSpace(input.ExtraMetadataJSON),
		Remark:            strings.TrimSpace(input.Remark),
		TestStatus:        "untested",
	}

	if err := db.Create(&node).Error; err != nil {
		return nil, fmt.Errorf("保存节点失败: %w", err)
	}

	utils.GetLogger().Infof("新增代理节点 [%s] (%s %s:%d)", node.Name, strings.ToUpper(node.Protocol), node.Host, node.Port)
	dto := node.ToDTO()
	return &dto, nil
}

// UpdateNode updates an existing node while preserving encrypted secrets unless explicitly modified or cleared.
func (s *NodeService) UpdateNode(input models.NodeInput) (*models.NodeDTO, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}
	if input.ID == 0 {
		return nil, errors.New("节点 ID 不能为空")
	}
	if err := validateNodeInput(&input, false); err != nil {
		return nil, err
	}

	var existing models.Node
	if err := db.First(&existing, input.ID).Error; err != nil {
		return nil, fmt.Errorf("节点不存在 (ID=%d)", input.ID)
	}

	existing.Name = strings.TrimSpace(input.Name)
	existing.Protocol = normalizeProtocol(input.Protocol)
	existing.ConnectorType = strings.ToLower(strings.TrimSpace(input.ConnectorType))
	existing.DialerType = strings.ToLower(strings.TrimSpace(input.DialerType))
	if strings.TrimSpace(input.SSHMode) != "" {
		existing.SSHMode = strings.TrimSpace(input.SSHMode)
	}
	existing.Host = strings.TrimSpace(input.Host)
	existing.Port = input.Port
	if strings.TrimSpace(input.Network) != "" {
		existing.Network = strings.TrimSpace(input.Network)
	}
	existing.Username = strings.TrimSpace(input.Username)
	existing.Cipher = strings.TrimSpace(input.Cipher)
	existing.HostKey = strings.TrimSpace(input.HostKey)
	existing.TLSServerName = strings.TrimSpace(input.TLSServerName)
	existing.SkipVerify = input.SkipVerify
	existing.TLSALPN = strings.TrimSpace(input.TLSALPN)
	existing.CertID = input.CertID
	existing.TLSCertFile = strings.TrimSpace(input.TLSCertFile)
	existing.TLSKeyFile = strings.TrimSpace(input.TLSKeyFile)
	existing.TLSCAFile = strings.TrimSpace(input.TLSCAFile)
	existing.UTLSFingerprint = strings.TrimSpace(input.UTLSFingerprint)
	existing.TransportPath = strings.TrimSpace(input.TransportPath)
	existing.TransportHost = strings.TrimSpace(input.TransportHost)
	existing.TunnelID = strings.TrimSpace(input.TunnelID)
	existing.Bypass = strings.TrimSpace(input.Bypass)
	existing.Resolver = strings.TrimSpace(input.Resolver)
	existing.Hosts = strings.TrimSpace(input.Hosts)
	existing.MatcherRule = strings.TrimSpace(input.MatcherRule)
	existing.MatcherPriority = input.MatcherPriority
	existing.ProbeJSON = strings.TrimSpace(input.ProbeJSON)
	existing.HTTPRewriteJSON = strings.TrimSpace(input.HTTPRewriteJSON)
	existing.ExtraMetadataJSON = strings.TrimSpace(input.ExtraMetadataJSON)
	existing.Remark = strings.TrimSpace(input.Remark)

	if input.ClearPassword {
		existing.Credential = ""
	} else if input.Password != "" {
		enc, err := security.EncryptString(input.Password)
		if err != nil {
			return nil, err
		}
		existing.Credential = enc
	}

	if input.ClearPrivateKey {
		existing.PrivateKey = ""
	} else if strings.TrimSpace(input.PrivateKey) != "" {
		enc, err := security.EncryptString(input.PrivateKey)
		if err != nil {
			return nil, err
		}
		existing.PrivateKey = enc
	}

	if input.ClearPassphrase {
		existing.Passphrase = ""
	} else if input.Passphrase != "" {
		enc, err := security.EncryptString(input.Passphrase)
		if err != nil {
			return nil, err
		}
		existing.Passphrase = enc
	}

	if existing.Protocol == models.ProtocolSSH {
		if existing.Username == "" {
			return nil, errors.New("SSH 节点必须填写用户名")
		}
		if existing.Credential == "" && existing.PrivateKey == "" {
			return nil, errors.New("SSH 节点必须保留或填写密码或 SSH 私钥")
		}
	}

	security.CleanupNodeRuntimeKeys(existing.ID)

	if err := db.Save(&existing).Error; err != nil {
		return nil, fmt.Errorf("更新节点失败: %w", err)
	}

	utils.GetLogger().Infof("已更新代理节点 [%s] (%s %s:%d)", existing.Name, strings.ToUpper(existing.Protocol), existing.Host, existing.Port)
	dto := existing.ToDTO()
	return &dto, nil
}

// ImportNodesFromLinks parses one or multiple proxy URI lines (`ss://`, `socks5://`, `http://`, `https://`, `relay+wss://`, `ssh://`, etc.) and adds them into SQLite.
func (s *NodeService) ImportNodesFromLinks(rawLinks string) ([]models.NodeDTO, error) {
	lines := strings.Split(strings.ReplaceAll(rawLinks, "\r\n", "\n"), "\n")
	var added []models.NodeDTO
	var errs []string

	for idx, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		in, err := parseProxyURI(line, idx+1)
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		dto, err := s.AddNode(*in)
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		added = append(added, *dto)
	}

	if len(added) == 0 {
		if len(errs) > 0 {
			return nil, errors.New(strings.Join(errs, "; "))
		}
		return nil, errors.New("未识别到有效的节点链接")
	}
	return added, nil
}

func parseProxyURI(raw string, seq int) (*models.NodeInput, error) {
	// Handle SIP002 base64 `ss://BASE64@host:port#name` or `ss://BASE64#name`
	if strings.HasPrefix(strings.ToLower(raw), "ss://") && !strings.Contains(strings.Split(raw, "#")[0][5:], ":") {
		rest := raw[5:]
		var frag string
		if idx := strings.Index(rest, "#"); idx >= 0 {
			frag, _ = url.QueryUnescape(rest[idx+1:])
			rest = rest[:idx]
		}
		decoded, err := decodeFlexibleBase64(rest)
		if err == nil && strings.Contains(decoded, "@") {
			raw = "ss://" + decoded
			if frag != "" {
				raw += "#" + url.QueryEscape(frag)
			}
		}
	}

	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("解析链接失败 (%s): %w", raw, err)
	}

	scheme := strings.ToLower(strings.TrimSpace(u.Scheme))
	if scheme == "" {
		return nil, fmt.Errorf("链接缺少协议头 (如 socks5://, ss://, relay+wss://)")
	}

	host := u.Hostname()
	port, _ := strconv.Atoi(u.Port())
	if host == "" || port <= 0 {
		return nil, fmt.Errorf("链接缺少有效的服务器地址或端口: %s", raw)
	}

	var user, pass string
	if u.User != nil {
		user = u.User.Username()
		pass, _ = u.User.Password()
		// Handle SIP002 `ss://BASE64(method:password)@host:port`
		if strings.HasPrefix(scheme, "ss") && pass == "" && user != "" {
			if dec, derr := decodeFlexibleBase64(user); derr == nil && strings.Contains(dec, ":") {
				parts := strings.SplitN(dec, ":", 2)
				user, pass = parts[0], parts[1]
			}
		}
	}

	name := strings.TrimSpace(u.Fragment)
	if name == "" {
		name = fmt.Sprintf("导入-%s-%s:%d-%d", strings.ToUpper(scheme), host, port, seq)
	}

	var connType, dialType string
	proto := models.ProtocolSOCKS5
	sshMode := models.SSHModeOpenSSH
	var cipher string

	if strings.Contains(scheme, "+") {
		sp := strings.SplitN(scheme, "+", 2)
		connType, dialType = sp[0], sp[1]
		proto = models.ProtocolCustom
	} else {
		switch scheme {
		case "socks5", "socks5h", "socks":
			proto = models.ProtocolSOCKS5
		case "socks4", "socks4a":
			proto = models.ProtocolSOCKS4
		case "http":
			proto = models.ProtocolHTTP
		case "https":
			proto = models.ProtocolHTTPS
		case "http2", "h2":
			proto = models.ProtocolHTTP2
		case "ss":
			proto = models.ProtocolSS
			cipher = user
			user = ""
		case "ssu":
			proto = models.ProtocolSSU
			cipher = user
			user = ""
		case "relay":
			proto = models.ProtocolRelay
		case "ssh":
			proto = models.ProtocolSSH
			sshMode = models.SSHModeGostSSH
		case "sshd":
			proto = models.ProtocolSSH
			sshMode = models.SSHModeOpenSSH
		case "sni":
			proto = models.ProtocolSNI
		default:
			proto = models.ProtocolCustom
			connType = scheme
			dialType = "tcp"
		}
	}

	if connType == "ss" || connType == "ssu" {
		cipher = user
		user = ""
	}

	q := u.Query()
	path := u.Path
	if q.Get("path") != "" {
		path = q.Get("path")
	}

	return &models.NodeInput{
		Name:          name,
		Protocol:      proto,
		ConnectorType: connType,
		DialerType:    dialType,
		SSHMode:       sshMode,
		Host:          host,
		Port:          port,
		Username:      user,
		Cipher:        cipher,
		Password:      pass,
		TLSServerName: q.Get("sni"),
		SkipVerify:    true,
		TransportPath: path,
		TransportHost: q.Get("host"),
		Remark:        "通过代理链接一键导入",
	}, nil
}

func decodeFlexibleBase64(s string) (string, error) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "-", "+")
	s = strings.ReplaceAll(s, "_", "/")
	if mod := len(s) % 4; mod != 0 {
		s += strings.Repeat("=", 4-mod)
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// DuplicateNode clones an existing node including its DPAPI-encrypted credentials.
func (s *NodeService) DuplicateNode(id uint) (*models.NodeDTO, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}

	var src models.Node
	if err := db.First(&src, id).Error; err != nil {
		return nil, fmt.Errorf("原节点不存在 (ID=%d)", id)
	}

	clone := src
	clone.ID = 0
	clone.Name = src.Name + " - 副本"
	clone.TestStatus = "untested"
	clone.TestLatency = 0
	clone.TestError = ""
	clone.LastTestAt = nil

	if err := db.Create(&clone).Error; err != nil {
		return nil, fmt.Errorf("复制节点失败: %w", err)
	}

	utils.GetLogger().Infof("已复制节点 [%s] -> [%s]", src.Name, clone.Name)
	dto := clone.ToDTO()
	return &dto, nil
}

// DeleteNode deletes a node, cleans up any runtime key files, and removes references from non-running chains.
func (s *NodeService) DeleteNode(id uint) error {
	db := database.GetDB()
	if db == nil {
		return errors.New("数据库未初始化")
	}

	var node models.Node
	if err := db.First(&node, id).Error; err != nil {
		return fmt.Errorf("节点不存在 (ID=%d)", id)
	}

	gm := engine.GetGostManager()
	st := gm.GetStatus("")
	if st.Running && st.ChainID > 0 {
		var count int64
		db.Model(&models.ProxyChainNode{}).Where("chain_id = ? AND node_id = ?", st.ChainID, id).Count(&count)
		if count > 0 {
			return fmt.Errorf("节点 [%s] 正被当前运行中的代理链 [%s] 使用，请先停止代理后再删除", node.Name, st.ChainName)
		}
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		var affected []models.ProxyChainNode
		if err := tx.Where("node_id = ?", id).Find(&affected).Error; err != nil {
			return err
		}
		chainIDs := make(map[uint]bool)
		for _, a := range affected {
			chainIDs[a.ChainID] = true
		}
		if err := tx.Where("node_id = ?", id).Delete(&models.ProxyChainNode{}).Error; err != nil {
			return err
		}
		for cid := range chainIDs {
			var remaining []models.ProxyChainNode
			if err := tx.Where("chain_id = ?", cid).Order("sort_order ASC").Find(&remaining).Error; err == nil {
				for idx := range remaining {
					if remaining[idx].SortOrder != idx {
						tx.Model(&models.ProxyChainNode{}).Where("id = ?", remaining[idx].ID).Update("sort_order", idx)
					}
				}
			}
		}
		tx.Model(&models.Node{}).Where("id = ?", id).Updates(map[string]any{
			"credential":  "",
			"private_key": "",
			"passphrase":  "",
		})
		return tx.Delete(&models.Node{}, id).Error
	})
	if err != nil {
		return fmt.Errorf("删除节点失败: %w", err)
	}

	security.CleanupNodeRuntimeKeys(id)
	utils.GetLogger().Infof("已删除节点 [%s] 并清理关联凭据", node.Name)
	return nil
}

// GetDecryptedNode loads a single node and decrypts its DPAPI credentials in memory.
func (s *NodeService) GetDecryptedNode(id uint) (*models.DecryptedNode, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}
	var node models.Node
	if err := db.First(&node, id).Error; err != nil {
		return nil, fmt.Errorf("节点不存在 (ID=%d)", id)
	}
	return DecryptNodeModel(&node)
}

// GetAllDecryptedNodesMap returns a map of all nodes decrypted in memory for multi-hop/hop-group compilation.
func (s *NodeService) GetAllDecryptedNodesMap() (map[uint]*models.DecryptedNode, error) {
	db := database.GetDB()
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}
	var nodes []models.Node
	if err := db.Find(&nodes).Error; err != nil {
		return nil, err
	}
	out := make(map[uint]*models.DecryptedNode, len(nodes))
	for i := range nodes {
		dn, err := DecryptNodeModel(&nodes[i])
		if err == nil {
			out[nodes[i].ID] = dn
		}
	}
	return out, nil
}

// DecryptNodeModel decrypts DPAPI fields of a Node model into memory.
func DecryptNodeModel(node *models.Node) (*models.DecryptedNode, error) {
	dn := &models.DecryptedNode{
		Node: *node,
	}
	if node.Credential != "" {
		p, err := security.DecryptString(node.Credential)
		if err != nil {
			return nil, fmt.Errorf("解密节点 [%s] 密码失败: %w", node.Name, err)
		}
		dn.PlainPassword = p
	}
	if node.PrivateKey != "" {
		pk, err := security.DecryptString(node.PrivateKey)
		if err != nil {
			return nil, fmt.Errorf("解密节点 [%s] SSH 私钥失败: %w", node.Name, err)
		}
		dn.PlainPrivateKey = pk
	}
	if node.Passphrase != "" {
		pp, err := security.DecryptString(node.Passphrase)
		if err != nil {
			return nil, fmt.Errorf("解密节点 [%s] 私钥口令失败: %w", node.Name, err)
		}
		dn.PlainPassphrase = pp
	}
	return dn, nil
}

func normalizeProtocol(proto string) string {
	switch strings.ToLower(strings.TrimSpace(proto)) {
	case "socks5", "socks":
		return models.ProtocolSOCKS5
	case "socks4", "socks4a":
		return models.ProtocolSOCKS4
	case "http", "http_connect", "http-connect":
		return models.ProtocolHTTP
	case "https", "https_connect", "https-connect", "https connect":
		return models.ProtocolHTTPS
	case "http2", "h2":
		return models.ProtocolHTTP2
	case "ss", "shadowsocks":
		return models.ProtocolSS
	case "ssu":
		return models.ProtocolSSU
	case "relay":
		return models.ProtocolRelay
	case "ssh", "sshd":
		return models.ProtocolSSH
	case "sni":
		return models.ProtocolSNI
	case "tunnel":
		return models.ProtocolTunnel
	case "masque":
		return models.ProtocolMASQUE
	case "forward":
		return models.ProtocolForward
	case "direct":
		return models.ProtocolDirect
	case "custom":
		return models.ProtocolCustom
	default:
		return strings.ToLower(strings.TrimSpace(proto))
	}
}

func validateNodeInput(input *models.NodeInput, isCreate bool) error {
	if strings.TrimSpace(input.Name) == "" {
		return errors.New("请输入节点名称")
	}
	proto := normalizeProtocol(input.Protocol)
	switch proto {
	case models.ProtocolSOCKS5, models.ProtocolSOCKS4, models.ProtocolHTTP, models.ProtocolHTTPS,
		models.ProtocolHTTP2, models.ProtocolSS, models.ProtocolSSU, models.ProtocolRelay,
		models.ProtocolSSH, models.ProtocolSNI, models.ProtocolTunnel, models.ProtocolMASQUE,
		models.ProtocolForward, models.ProtocolDirect, models.ProtocolCustom:
	default:
		return fmt.Errorf("不支持的协议类型: %s", input.Protocol)
	}
	// Strip accidental host:port pasted into Host field
	if h, pStr, err := net.SplitHostPort(strings.TrimSpace(input.Host)); err == nil && h != "" {
		if p, perr := strconv.Atoi(pStr); perr == nil && p > 0 && p <= 65535 {
			input.Host = h
			input.Port = p
		}
	}
	if proto != models.ProtocolDirect && strings.TrimSpace(input.Host) == "" {
		return errors.New("请输入服务器地址 (IP 或域名)")
	}
	if proto != models.ProtocolDirect && (input.Port <= 0 || input.Port > 65535) {
		return fmt.Errorf("服务器端口必须在 1 ~ 65535 之间 (当前: %d)", input.Port)
	}
	if isCreate && proto == models.ProtocolSSH {
		if strings.TrimSpace(input.Username) == "" {
			return errors.New("SSH 节点必须填写用户名")
		}
		if input.Password == "" && strings.TrimSpace(input.PrivateKey) == "" {
			return errors.New("SSH 节点必须填写密码或提供 SSH 私钥")
		}
	}
	return nil
}
