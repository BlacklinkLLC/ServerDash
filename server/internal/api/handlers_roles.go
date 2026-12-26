package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"serverdash/internal/auth"
	"serverdash/internal/store"
)

var (
	errGrantTooMuch = errors.New("you can't give someone permissions you don't have yourself")
	errOutranked    = errors.New("this account has permissions you don't have, so you can't change it")
)

// grantable returns the role if the caller may hand it out.
func (s *Server) grantable(r *http.Request, id string) (store.RoleInfo, error) {
	role, err := s.store.GetRole(r.Context(), store.Role(id))
	if errors.Is(err, store.ErrNotFound) {
		return role, errors.New("there's no such role")
	} else if err != nil {
		return role, err
	}
	if actor, _ := auth.UserFromContext(r.Context()); !actor.Permissions.Covers(role.Permissions) {
		return role, errGrantTooMuch
	}
	return role, nil
}

// manageable returns a user the caller may change. Without this, someone who
// can manage users could reset an admin's password and sign in as them.
func (s *Server) manageable(r *http.Request, id int64) (store.User, error) {
	u, err := s.store.UserByID(r.Context(), id)
	if err != nil {
		return u, err
	}
	if actor, _ := auth.UserFromContext(r.Context()); !actor.Permissions.Covers(u.Permissions) {
		return u, errOutranked
	}
	return u, nil
}

func statusForRoleErr(err error) int {
	switch {
	case errors.Is(err, errGrantTooMuch), errors.Is(err, errOutranked):
		return http.StatusForbidden
	case errors.Is(err, store.ErrRoleInUse), errors.Is(err, store.ErrLastAdmin), errors.Is(err, store.ErrRoleExists):
		return http.StatusConflict
	case errors.Is(err, store.ErrNotFound):
		return http.StatusNotFound
	}
	return http.StatusBadRequest
}

type roleDTO struct {
	store.RoleInfo
	Users int `json:"users"`
	// Grantable: the caller has everything it includes. Editable: they may
	// also change the role itself.
	Grantable bool `json:"grantable"`
	Editable  bool `json:"editable"`
}

func (s *Server) handleListRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := s.store.ListRoles(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	users, err := s.store.ListUsers(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	count := map[store.Role]int{}
	for _, u := range users {
		count[u.Role]++
	}
	actor, _ := auth.UserFromContext(r.Context())
	out := []roleDTO{}
	for _, role := range roles {
		can := actor.Permissions.Covers(role.Permissions)
		out = append(out, roleDTO{role, count[role.ID], can, can && !role.BuiltIn && role.ID != actor.Role})
	}
	writeJSON(w, http.StatusOK, map[string]any{"roles": out, "permissions": store.Permissions})
}

func decodeRole(r *http.Request) (store.RoleInfo, error) {
	var req struct {
		Name        string             `json:"name"`
		Description string             `json:"description"`
		Permissions []store.Permission `json:"permissions"`
	}
	if err := decodeJSON(r, &req); err != nil {
		return store.RoleInfo{}, err
	}
	role := store.RoleInfo{Name: strings.TrimSpace(req.Name), Description: strings.TrimSpace(req.Description), Permissions: store.KnownPermissions(req.Permissions)}
	if role.Name == "" || len([]rune(role.Name)) > 40 {
		return role, errors.New("the name must be 1 to 40 characters")
	}
	if len([]rune(role.Description)) > 200 {
		return role, errors.New("the description must be 200 characters or fewer")
	}
	for _, p := range req.Permissions {
		if !role.Permissions.Has(p) {
			return role, fmt.Errorf("unknown permission %q", p)
		}
	}
	if actor, _ := auth.UserFromContext(r.Context()); !actor.Permissions.Covers(role.Permissions) {
		return role, errGrantTooMuch
	}
	return role, nil
}

func (s *Server) handleCreateRole(w http.ResponseWriter, r *http.Request) {
	role, err := decodeRole(r)
	if err == nil {
		auditOf(r).Detail = roleChange(nil, role.Permissions)
		role, err = s.store.CreateRole(r.Context(), role)
	}
	if err != nil {
		writeError(w, statusForRoleErr(err), err)
		return
	}
	writeJSON(w, http.StatusCreated, role)
}

// editableRole finds the custom role in the path, if the caller may change it.
func (s *Server) editableRole(r *http.Request) (store.RoleInfo, error) {
	role, err := s.store.GetRole(r.Context(), store.Role(r.PathValue("id")))
	if err != nil {
		return role, err
	}
	actor, _ := auth.UserFromContext(r.Context())
	switch {
	case role.BuiltIn:
		return role, errors.New("built-in roles can't be changed; make a copy instead")
	case role.ID == actor.Role:
		return role, errors.New("you can't change your own role")
	case !actor.Permissions.Covers(role.Permissions):
		return role, errGrantTooMuch
	}
	return role, nil
}

func (s *Server) handleUpdateRole(w http.ResponseWriter, r *http.Request) {
	old, err := s.editableRole(r)
	if err != nil {
		writeError(w, statusForRoleErr(err), err)
		return
	}
	role, err := decodeRole(r)
	if err == nil {
		role.ID = old.ID
		auditOf(r).Detail = roleChange(old.Permissions, role.Permissions)
		if role.Name != old.Name {
			auditOf(r).Detail = strings.TrimSuffix("renamed to "+role.Name+"; "+auditOf(r).Detail, "; ")
		}
		err = s.store.UpdateRole(r.Context(), role)
	}
	if err != nil {
		writeError(w, statusForRoleErr(err), err)
		return
	}
	writeJSON(w, http.StatusOK, role)
}

func (s *Server) handleDeleteRole(w http.ResponseWriter, r *http.Request) {
	role, err := s.editableRole(r)
	if err == nil {
		err = s.store.DeleteRole(r.Context(), role.ID)
	}
	if err != nil {
		writeError(w, statusForRoleErr(err), err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// roleChange words the difference for the audit log.
func roleChange(before, after store.PermissionSet) string {
	var parts []string
	for _, d := range []struct {
		word     string
		from, to store.PermissionSet
	}{{"added", before, after}, {"removed", after, before}} {
		var ids []string
		for _, p := range d.to {
			if !d.from.Has(p) {
				ids = append(ids, string(p))
			}
		}
		if len(ids) > 0 {
			parts = append(parts, d.word+" "+strings.Join(ids, " "))
		}
	}
	return strings.Join(parts, "; ")
}
