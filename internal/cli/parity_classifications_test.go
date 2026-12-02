package cli

import "github.com/openshift-online/openshellctl/internal/parity"

type (
	upstreamCLITree  = parity.CLITree
	upstreamTreeCmd  = parity.CommandDef
	upstreamTreeFlag = parity.Flag
)

// classificationStatus is a typed constant for command implementation status.
type classificationStatus string

const (
	statusImplemented   classificationStatus = "implemented"
	statusUnimplemented classificationStatus = "unimplemented"
	statusExcluded      classificationStatus = "excluded"
	statusKnownGap      classificationStatus = "known_gap"
)

// commandClassification is the status of an upstream command in openshellctl.
type commandClassification struct {
	Status     classificationStatus // statusImplemented / statusUnimplemented / statusExcluded
	CardID     string               // MCS-XXXX for unimplemented
	DecisionID string               // D2 etc for excluded
}

// upstreamCommandClassifications maps "path/to/command" (e.g. "sandbox/create")
// to its implementation status in openshellctl. Every upstream leaf command must
// appear here — the test fails on unclassified entries.
var upstreamCommandClassifications = map[string]commandClassification{
	// Sandbox commands
	"sandbox/create":     {Status: statusImplemented},
	"sandbox/get":        {Status: statusImplemented},
	"sandbox/list":       {Status: statusImplemented},
	"sandbox/delete":     {Status: statusImplemented},
	"sandbox/stop":       {Status: statusImplemented},
	"sandbox/start":      {Status: statusImplemented},
	"sandbox/exec":       {Status: statusImplemented},
	"sandbox/connect":    {Status: statusImplemented},
	"sandbox/upload":     {Status: statusImplemented},
	"sandbox/download":   {Status: statusImplemented},
	"sandbox/ssh-config": {Status: statusImplemented},
	"sandbox/suspend":    {Status: statusUnimplemented, CardID: "MCS-1637"},
	"sandbox/resume":     {Status: statusUnimplemented, CardID: "MCS-1638"},

	// Sandbox provider subcommands
	"sandbox/provider/list":   {Status: statusImplemented},
	"sandbox/provider/attach": {Status: statusImplemented},
	"sandbox/provider/detach": {Status: statusImplemented},
	"sandbox/provider/status": {Status: statusUnimplemented, CardID: "MCS-1639"},

	// Sandbox template subcommands
	"sandbox/template/create": {Status: statusUnimplemented, CardID: "MCS-1640"},
	"sandbox/template/get":    {Status: statusUnimplemented, CardID: "MCS-1641"},
	"sandbox/template/list":   {Status: statusUnimplemented, CardID: "MCS-1642"},
	"sandbox/template/delete": {Status: statusUnimplemented, CardID: "MCS-1643"},

	// Top-level logs (leaf at top level)
	"logs": {Status: statusImplemented},

	// Policy commands
	"policy/lint":   {Status: statusImplemented},
	"policy/set":    {Status: statusUnimplemented, CardID: "MCS-1667"},
	"policy/update": {Status: statusUnimplemented, CardID: "MCS-1669"},
	"policy/get":    {Status: statusUnimplemented, CardID: "MCS-1665"},
	"policy/list":   {Status: statusUnimplemented, CardID: "MCS-1666"},
	"policy/delete": {Status: statusUnimplemented, CardID: "MCS-1668"},

	// Settings commands
	"settings/get":    {Status: statusUnimplemented, CardID: "MCS-1674"},
	"settings/set":    {Status: statusUnimplemented, CardID: "MCS-1675"},
	"settings/delete": {Status: statusUnimplemented, CardID: "MCS-1676"},

	// Rule commands
	"rule/get":         {Status: statusUnimplemented, CardID: "MCS-1677"},
	"rule/approve":     {Status: statusUnimplemented, CardID: "MCS-1678"},
	"rule/reject":      {Status: statusUnimplemented, CardID: "MCS-1679"},
	"rule/approve-all": {Status: statusUnimplemented, CardID: "MCS-1680"},
	"rule/clear":       {Status: statusUnimplemented, CardID: "MCS-1681"},
	"rule/history":     {Status: statusUnimplemented, CardID: "MCS-1682"},

	// Provider commands
	"provider/create":        {Status: statusImplemented},
	"provider/get":           {Status: statusImplemented},
	"provider/list":          {Status: statusImplemented},
	"provider/update":        {Status: statusImplemented},
	"provider/delete":        {Status: statusImplemented},
	"provider/list-profiles": {Status: statusUnimplemented, CardID: "MCS-1657"},

	// Provider profile subcommands (under provider/profile/)
	"provider/profile/list":     {Status: statusUnimplemented, CardID: "MCS-1656"},
	"provider/profile/describe": {Status: statusUnimplemented, CardID: "MCS-1656"},
	"provider/profile/export":   {Status: statusUnimplemented, CardID: "MCS-1656"},
	"provider/profile/import":   {Status: statusUnimplemented, CardID: "MCS-1656"},
	"provider/profile/update":   {Status: statusUnimplemented, CardID: "MCS-1656"},
	"provider/profile/lint":     {Status: statusUnimplemented, CardID: "MCS-1656"},
	"provider/profile/delete":   {Status: statusUnimplemented, CardID: "MCS-1656"},

	// Provider refresh subcommands
	"provider/refresh/status":         {Status: statusUnimplemented, CardID: "MCS-1658"},
	"provider/refresh/configure":      {Status: statusUnimplemented, CardID: "MCS-1659"},
	"provider/refresh/rotate":         {Status: statusUnimplemented, CardID: "MCS-1660"},
	"provider/refresh/delete":         {Status: statusUnimplemented, CardID: "MCS-1661"},
	"provider/refresh/inline-secrets": {Status: statusUnimplemented, CardID: "MCS-1662"},

	// Profile commands (top-level)
	"profile/list":     {Status: statusUnimplemented, CardID: "MCS-1649"},
	"profile/describe": {Status: statusUnimplemented, CardID: "MCS-1650"},
	"profile/export":   {Status: statusUnimplemented, CardID: "MCS-1651"},
	"profile/import":   {Status: statusUnimplemented, CardID: "MCS-1652"},
	"profile/update":   {Status: statusUnimplemented, CardID: "MCS-1653"},
	"profile/lint":     {Status: statusUnimplemented, CardID: "MCS-1654"},
	"profile/delete":   {Status: statusUnimplemented, CardID: "MCS-1655"},

	// Workspace commands
	"workspace/create": {Status: statusUnimplemented, CardID: "MCS-1683"},
	"workspace/get":    {Status: statusUnimplemented, CardID: "MCS-1684"},
	"workspace/list":   {Status: statusUnimplemented, CardID: "MCS-1685"},
	"workspace/delete": {Status: statusUnimplemented, CardID: "MCS-1686"},

	// Workspace member subcommands
	"workspace/member/add":    {Status: statusUnimplemented, CardID: "MCS-1687"},
	"workspace/member/remove": {Status: statusUnimplemented, CardID: "MCS-1688"},
	"workspace/member/list":   {Status: statusUnimplemented, CardID: "MCS-1689"},

	// Secret commands
	"secret/create": {Status: statusUnimplemented, CardID: "MCS-1691"},
	"secret/update": {Status: statusUnimplemented, CardID: "MCS-1692"},
	"secret/get":    {Status: statusUnimplemented, CardID: "MCS-1693"},
	"secret/list":   {Status: statusUnimplemented, CardID: "MCS-1694"},
	"secret/delete": {Status: statusUnimplemented, CardID: "MCS-1695"},

	// Gateway commands
	"gateway/add":    {Status: statusImplemented},
	"gateway/remove": {Status: statusImplemented},
	"gateway/login":  {Status: statusImplemented},
	"gateway/logout": {Status: statusImplemented},
	"gateway/select": {Status: statusImplemented},
	"gateway/info":   {Status: statusUnimplemented, CardID: "MCS-1710"},
	"gateway/list":   {Status: statusImplemented},

	// Forward commands
	"forward/start":   {Status: statusUnimplemented, CardID: "MCS-1701"},
	"forward/stop":    {Status: statusUnimplemented, CardID: "MCS-1704"},
	"forward/list":    {Status: statusUnimplemented, CardID: "MCS-1703"},
	"forward/service": {Status: statusUnimplemented, CardID: "MCS-1700"},

	// Service commands
	"service/expose": {Status: statusUnimplemented, CardID: "MCS-1696"},
	"service/list":   {Status: statusUnimplemented, CardID: "MCS-1697"},
	"service/get":    {Status: statusUnimplemented, CardID: "MCS-1698"},
	"service/delete": {Status: statusUnimplemented, CardID: "MCS-1699"},

	// Top-level leaf commands
	"status":       {Status: statusUnimplemented, CardID: "MCS-1711"},
	"whoami":       {Status: statusImplemented},
	"doctor/check": {Status: statusUnimplemented, CardID: "MCS-1712"},
	"completions":  {Status: statusUnimplemented, CardID: "MCS-1713"},
	// Excluded
	"term": {Status: statusExcluded, DecisionID: "D2"},
	// Unimplemented top-level
	"ssh-proxy": {Status: statusUnimplemented, CardID: "MCS-1626"},
}

// globalFlagClassification is the status of an upstream global flag in
// openshellctl.
type globalFlagClassification struct {
	Status     classificationStatus // statusImplemented, etc.
	CardID     string               // MCS-XXXX for known_gap
	DecisionID string               // for excluded
}

// upstreamGlobalFlagClassifications maps upstream global flag long names to
// their implementation status in openshellctl. Every upstream global flag
// must appear here.
var upstreamGlobalFlagClassifications = map[string]globalFlagClassification{
	"gateway":          {Status: statusImplemented},
	"gateway-endpoint": {Status: statusImplemented},
	"gateway-insecure": {Status: statusImplemented},
	"workspace":        {Status: statusImplemented},
	"verbose":          {Status: statusImplemented},
	"color":            {Status: statusKnownGap, CardID: "MCS-1716"},
	"help":             {Status: statusExcluded, DecisionID: "cobra-builtin-help-version"},
	"version":          {Status: statusExcluded, DecisionID: "cobra-builtin-help-version"},
}

// upstreamPinTag is the single source of truth for the upstream tag used in
// parity tests. It must match line 1 of hack/openshell-pin.
const upstreamPinTag = "v0.1.10"

// extensionsDoc is the JSON schema of hack/parity/openshellctl_extensions.json.
type extensionsDoc struct {
	ExtensionCommands []string `json:"extension_commands"`
}

// --- Gap maps ---

var knownFlagGaps = map[string]map[string]string{
	"sandbox/list": {
		"page-size":  "MCS-1631",
		"page-token": "MCS-1631",
	},
	"sandbox/get": {
		"policy-only": "MCS-1630",
	},
	"sandbox/create": {
		"template":                  "MCS-1644",
		"expose":                    "MCS-1696",
		"expose-authorization-mode": "MCS-1696",
		"restart-policy":            "MCS-1645",
		"timeout":                   "MCS-1646",
		"annotation":                "MCS-1645",
		"env-from":                  "MCS-1645",
	},
	"sandbox/exec": {
		"no-login-shell": "MCS-1628",
	},
	"sandbox/provider/attach": {
		"wait":    "MCS-1632",
		"timeout": "MCS-1632",
		"output":  "MCS-1632",
	},
	"sandbox/provider/detach": {
		"wait":    "MCS-1632",
		"timeout": "MCS-1632",
		"output":  "MCS-1632",
	},
	"sandbox/provider/list": {
		"page-size":  "MCS-1631",
		"page-token": "MCS-1631",
		"output":     "MCS-1632",
	},
	"provider/list": {
		"page-size":      "MCS-1631",
		"page-token":     "MCS-1631",
		"label-selector": "MCS-1631",
	},
	"provider/create": {
		"label":           "MCS-1633",
		"from-oidc-token": "MCS-1633",
	},
	"provider/update": {
		"from-oidc-token": "MCS-1633",
		"wait":            "MCS-1633",
		"timeout":         "MCS-1633",
		"output":          "MCS-1633",
	},
	"whoami": {
		"output": "MCS-1635",
	},
	"gateway/add": {
		"remote": "MCS-1715",
		"local":  "MCS-1715",
	},
}

var knownPositionalGaps = map[string]string{
	"sandbox/exec":   "MCS-1628",
	"sandbox/delete": "MCS-1629",
	"sandbox/create": "MCS-1629",
	"gateway/login":  "MCS-1715",
	"gateway/logout": "MCS-1715",
}

var knownShortFlagGaps = map[string]string{}

var knownConflictGaps = map[string]string{
	"sandbox/delete/all":                  "MCS-1629",
	"sandbox/create/template":             "MCS-1629",
	"sandbox/create/upload":               "MCS-1629",
	"sandbox/create/no-keep":              "MCS-1629",
	"sandbox/create/editor":               "MCS-1629",
	"sandbox/create/forward":              "MCS-1629",
	"sandbox/create/expose":               "MCS-1629",
	"sandbox/create/detach":               "MCS-1629",
	"sandbox/create/output":               "MCS-1629",
	"sandbox/exec/name":                   "MCS-1628",
	"provider/create/from-existing":       "MCS-1663",
	"provider/create/credential":          "MCS-1663",
	"provider/create/from-gcloud-adc":     "MCS-1663",
	"provider/create/from-oidc-token":     "MCS-1633",
	"provider/create/runtime-credentials": "MCS-1663",
	"sandbox/get/policy-only":             "MCS-1630",
	"sandbox/list/ids":                    "MCS-1631",
	"sandbox/list/names":                  "MCS-1631",
	"sandbox/list/output":                 "MCS-1631",
	"provider/list/names":                 "MCS-1631",
	"provider/list/output":                "MCS-1631",
	"provider/update/from-existing":       "MCS-1633",
	"provider/update/from-oidc-token":     "MCS-1633",
	"provider/update/credential":          "MCS-1633",
	"gateway/add/remote":                  "MCS-1715",
	"gateway/add/local":                   "MCS-1715",
	"gateway/add/oidc-issuer":             "MCS-1715",
}

var enforcedConflicts = map[string]string{}

var enforcedRequires = map[string]string{}

var knownRequiresGaps = map[string]string{
	"gateway/add/oidc-client-id":               "MCS-1715",
	"gateway/add/oidc-audience":                "MCS-1715",
	"gateway/add/oidc-scopes":                  "MCS-1715",
	"sandbox/create/no-git-ignore":             "MCS-1629",
	"sandbox/create/expose-authorization-mode": "MCS-1629",
}

var knownDefaultGaps = map[string]string{
	"sandbox/create/output":      "MCS-1629",
	"gateway/add/oidc-client-id": "MCS-1715",
}

var knownArgGroupGaps = map[string]string{
	"provider/create/cred_source": "MCS-1663",
}
