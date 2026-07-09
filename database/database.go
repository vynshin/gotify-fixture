// Package database provides a trivial in-memory fake standing in for gotify's
// real GORM+SQLite database layer. It exists purely so that router.go and the
// real handler/middleware business logic can be verified without gotify's real
// DB test-suite fragility (a SQLite connection-pool deadlock).
//
// Semantics deliberately mirror what the real handlers (api/*.go, auth/*.go,
// plugin/manager.go) actually expect: a "get by X" lookup that finds nothing
// returns (nil, nil), not an error - only a genuine storage failure should
// return a non-nil error. This fake never fails, so it never returns an error
// itself; the error return values exist purely to satisfy the interfaces the
// handlers declare.
package database

import (
	"sort"
	"sync"
	"time"

	"github.com/gotify/server/v2/model"
)

// GormDatabase is the in-memory fake database. The name matches the real
// gotify package so router.Create's signature (func Create(db
// *database.GormDatabase, ...)) works unmodified.
type GormDatabase struct {
	mu sync.Mutex

	nextUserID        uint
	nextClientID      uint
	nextApplicationID uint
	nextMessageID     uint
	nextPluginConfID  uint

	users        map[uint]*model.User
	clients      map[uint]*model.Client
	applications map[uint]*model.Application
	messages     map[uint]*model.Message
	pluginConfs  map[uint]*model.PluginConf
}

// New creates a new, empty in-memory database.
func New() *GormDatabase {
	return &GormDatabase{
		users:        map[uint]*model.User{},
		clients:      map[uint]*model.Client{},
		applications: map[uint]*model.Application{},
		messages:     map[uint]*model.Message{},
		pluginConfs:  map[uint]*model.PluginConf{},
	}
}

// Ping reports whether the database is reachable. The in-memory fake is
// always reachable.
func (d *GormDatabase) Ping() error {
	return nil
}

// ---- Applications ----

func (d *GormDatabase) GetApplicationByToken(token string) (*model.Application, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, a := range d.applications {
		if a.Token == token {
			cp := *a
			return &cp, nil
		}
	}
	return nil, nil
}

func (d *GormDatabase) GetApplicationByID(id uint) (*model.Application, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if a, ok := d.applications[id]; ok {
		cp := *a
		return &cp, nil
	}
	return nil, nil
}

func (d *GormDatabase) GetApplicationsByUser(userID uint) ([]*model.Application, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var result []*model.Application
	for _, a := range d.applications {
		if a.UserID == userID {
			cp := *a
			result = append(result, &cp)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

func (d *GormDatabase) CreateApplication(application *model.Application) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.nextApplicationID++
	application.ID = d.nextApplicationID
	if application.CreatedAt.IsZero() {
		application.CreatedAt = time.Now()
	}
	cp := *application
	d.applications[application.ID] = &cp
	return nil
}

func (d *GormDatabase) UpdateApplication(application *model.Application) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	cp := *application
	d.applications[application.ID] = &cp
	return nil
}

func (d *GormDatabase) DeleteApplicationByID(id uint) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.applications, id)
	return nil
}

func (d *GormDatabase) UpdateApplicationTokenLastUsed(token string, t *time.Time) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, a := range d.applications {
		if a.Token == token {
			a.LastUsed = t
			return nil
		}
	}
	return nil
}

// ---- Clients ----

func (d *GormDatabase) GetClientByToken(token string) (*model.Client, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, c := range d.clients {
		if c.Token == token {
			cp := *c
			return &cp, nil
		}
	}
	return nil, nil
}

func (d *GormDatabase) GetClientByID(id uint) (*model.Client, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if c, ok := d.clients[id]; ok {
		cp := *c
		return &cp, nil
	}
	return nil, nil
}

func (d *GormDatabase) GetClientsByUser(userID uint) ([]*model.Client, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var result []*model.Client
	for _, c := range d.clients {
		if c.UserID == userID {
			cp := *c
			result = append(result, &cp)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

func (d *GormDatabase) CreateClient(client *model.Client) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.nextClientID++
	client.ID = d.nextClientID
	if client.CreatedAt.IsZero() {
		client.CreatedAt = time.Now()
	}
	client.PopulateExpiresAt()
	cp := *client
	d.clients[client.ID] = &cp
	return nil
}

func (d *GormDatabase) UpdateClient(client *model.Client) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	client.PopulateExpiresAt()
	cp := *client
	d.clients[client.ID] = &cp
	return nil
}

func (d *GormDatabase) UpdateClientElevatedUntil(id uint, t *time.Time) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if c, ok := d.clients[id]; ok {
		c.ElevatedUntil = t
	}
	return nil
}

func (d *GormDatabase) DeleteClientByID(id uint) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.clients, id)
	return nil
}

func (d *GormDatabase) UpdateClientTokensLastUsedAndExpiresAt(tokens []string, t *time.Time) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(tokens) == 0 {
		return nil
	}
	set := make(map[string]struct{}, len(tokens))
	for _, tok := range tokens {
		set[tok] = struct{}{}
	}
	for _, c := range d.clients {
		if _, ok := set[c.Token]; ok {
			c.LastUsed = t
			c.PopulateExpiresAt()
		}
	}
	return nil
}

func (d *GormDatabase) CleanupExpiredClients(now time.Time) ([]*model.Client, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var expired []*model.Client
	for id, c := range d.clients {
		if c.ExpiresAt != nil && !now.Before(*c.ExpiresAt) {
			cp := *c
			expired = append(expired, &cp)
			delete(d.clients, id)
		}
	}
	return expired, nil
}

// ---- Messages ----

func (d *GormDatabase) GetMessageByID(id uint) (*model.Message, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if m, ok := d.messages[id]; ok {
		cp := *m
		return &cp, nil
	}
	return nil, nil
}

func (d *GormDatabase) GetMessagesByUserSince(userID uint, limit int, since uint) ([]*model.Message, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	ownedApps := map[uint]bool{}
	for _, a := range d.applications {
		if a.UserID == userID {
			ownedApps[a.ID] = true
		}
	}
	var result []*model.Message
	for _, m := range d.messages {
		if !ownedApps[m.ApplicationID] {
			continue
		}
		if since != 0 && m.ID >= since {
			continue
		}
		cp := *m
		result = append(result, &cp)
	}
	return sortAndLimitMessages(result, limit), nil
}

func (d *GormDatabase) GetMessagesByApplicationSince(appID uint, limit int, since uint) ([]*model.Message, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var result []*model.Message
	for _, m := range d.messages {
		if m.ApplicationID != appID {
			continue
		}
		if since != 0 && m.ID >= since {
			continue
		}
		cp := *m
		result = append(result, &cp)
	}
	return sortAndLimitMessages(result, limit), nil
}

func sortAndLimitMessages(result []*model.Message, limit int) []*model.Message {
	sort.Slice(result, func(i, j int) bool { return result[i].ID > result[j].ID })
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result
}

func (d *GormDatabase) CreateMessage(message *model.Message) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.nextMessageID++
	message.ID = d.nextMessageID
	if message.Date.IsZero() {
		message.Date = time.Now()
	}
	cp := *message
	d.messages[message.ID] = &cp
	return nil
}

func (d *GormDatabase) DeleteMessageByID(id uint) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.messages, id)
	return nil
}

func (d *GormDatabase) DeleteMessagesByApplication(applicationID uint) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for id, m := range d.messages {
		if m.ApplicationID == applicationID {
			delete(d.messages, id)
		}
	}
	return nil
}

func (d *GormDatabase) DeleteMessagesByUser(userID uint) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	ownedApps := map[uint]bool{}
	for _, a := range d.applications {
		if a.UserID == userID {
			ownedApps[a.ID] = true
		}
	}
	for id, m := range d.messages {
		if ownedApps[m.ApplicationID] {
			delete(d.messages, id)
		}
	}
	return nil
}

// ---- Users ----

func (d *GormDatabase) GetUsers() ([]*model.User, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var result []*model.User
	for _, u := range d.users {
		cp := *u
		result = append(result, &cp)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

func (d *GormDatabase) GetUserByID(id uint) (*model.User, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if u, ok := d.users[id]; ok {
		cp := *u
		return &cp, nil
	}
	return nil, nil
}

func (d *GormDatabase) GetUserByName(name string) (*model.User, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, u := range d.users {
		if u.Name == name {
			cp := *u
			return &cp, nil
		}
	}
	return nil, nil
}

func (d *GormDatabase) CreateUser(user *model.User) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.nextUserID++
	user.ID = d.nextUserID
	if user.CreatedAt.IsZero() {
		user.CreatedAt = time.Now()
	}
	cp := *user
	d.users[user.ID] = &cp
	return nil
}

func (d *GormDatabase) UpdateUser(user *model.User) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	cp := *user
	d.users[user.ID] = &cp
	return nil
}

func (d *GormDatabase) DeleteUserByID(id uint) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.users, id)
	return nil
}

// CountUser counts users, optionally matching a *model.User condition (only
// the Admin field is honored, which is all the real handlers ever query by).
func (d *GormDatabase) CountUser(condition ...any) (int64, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(condition) == 0 {
		return int64(len(d.users)), nil
	}
	if cond, ok := condition[0].(*model.User); ok && cond.Admin {
		var n int64
		for _, u := range d.users {
			if u.Admin {
				n++
			}
		}
		return n, nil
	}
	return int64(len(d.users)), nil
}

// ---- Plugin configs ----

func (d *GormDatabase) GetPluginConfByUser(userid uint) ([]*model.PluginConf, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var result []*model.PluginConf
	for _, p := range d.pluginConfs {
		if p.UserID == userid {
			cp := *p
			result = append(result, &cp)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

func (d *GormDatabase) GetPluginConfByUserAndPath(userid uint, path string) (*model.PluginConf, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, p := range d.pluginConfs {
		if p.UserID == userid && p.ModulePath == path {
			cp := *p
			return &cp, nil
		}
	}
	return nil, nil
}

func (d *GormDatabase) GetPluginConfByApplicationID(appid uint) (*model.PluginConf, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, p := range d.pluginConfs {
		if p.ApplicationID == appid {
			cp := *p
			return &cp, nil
		}
	}
	return nil, nil
}

func (d *GormDatabase) GetPluginConfByID(id uint) (*model.PluginConf, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if p, ok := d.pluginConfs[id]; ok {
		cp := *p
		return &cp, nil
	}
	return nil, nil
}

func (d *GormDatabase) GetPluginConfByToken(token string) (*model.PluginConf, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, p := range d.pluginConfs {
		if p.Token == token {
			cp := *p
			return &cp, nil
		}
	}
	return nil, nil
}

func (d *GormDatabase) CreatePluginConf(p *model.PluginConf) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.nextPluginConfID++
	p.ID = d.nextPluginConfID
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now()
	}
	cp := *p
	d.pluginConfs[p.ID] = &cp
	return nil
}

func (d *GormDatabase) UpdatePluginConf(p *model.PluginConf) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	cp := *p
	d.pluginConfs[p.ID] = &cp
	return nil
}
