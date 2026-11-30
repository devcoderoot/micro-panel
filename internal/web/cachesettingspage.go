package web

import (
	"net/http"
	"strings"

	"mcp/internal/ctl"
	"mcp/internal/services"
	"mcp/internal/webauth"
)

// cacheSetView is the settings page of Redis or memcached: the values in the config file and the unit the panel restarts.
type cacheSetView struct {
	services.CacheSettings
	Error string
}

func (s *Server) cacheSettingsPages(mux routeMux) {
	mux.HandleFunc("GET /services/{key}/settings", s.auth(s.cacheSettingsPage))
	mux.HandleFunc("POST /services/{key}/settings", s.auth(s.cacheSettingsSave))
}

func (s *Server) loadCacheSettings(key string, T translator) *cacheSetView {
	var info services.CacheSettings
	v := &cacheSetView{}
	if e := s.listText(T, ctl.Request{Op: "services.cacheinfo", SvcKey: key}, &info); e != "" {
		v.Error = e
		return v
	}
	v.CacheSettings = info
	return v
}

func (s *Server) cacheSettingsPage(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	key := r.PathValue("key")
	if services.ValidCacheKey(key) != nil {
		http.NotFound(w, r)
		return
	}
	T := translatorForWriter(w)
	s.show(w, http.StatusOK, ss, view{Page: "cachesettings", CacheSet: s.loadCacheSettings(key, T)})
}

func (s *Server) cacheSettingsSave(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	key := r.PathValue("key")
	if services.ValidCacheKey(key) != nil {
		http.NotFound(w, r)
		return
	}
	T := translatorForWriter(w)
	values := services.CacheSettings{
		Key:    key,
		Port:   strings.TrimSpace(r.PostFormValue("port")),
		Bind:   strings.TrimSpace(r.PostFormValue("bind")),
		Memory: strings.TrimSpace(r.PostFormValue("memory")),
	}
	if err := services.CheckCacheValues(values); err != nil {
		v := s.loadCacheSettings(key, T)
		v.Port, v.Bind, v.Memory = values.Port, values.Bind, values.Memory
		v.Error = T("cset.err.value", err.Error())
		s.show(w, http.StatusBadRequest, ss, view{Page: "cachesettings", CacheSet: v})
		return
	}
	res := s.runText(r, T, T("cset.saved", key), ctl.Request{
		Op: "services.cacheset", SvcKey: key,
		CachePort: values.Port, CacheBind: values.Bind, CacheMemory: values.Memory,
	})
	res.Back = "/services/" + key + "/settings"
	s.finish(w, r, res)
}
