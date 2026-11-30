package installer

import (
	"strings"
	"testing"

	"mcp/internal/distro"
)

func cacheFamily(t *testing.T, f distro.Family) {
	t.Helper()
	distro.SetForTest(f)
	t.Cleanup(func() { distro.SetForTest(distro.Debian) })
}

func planArgs(p Plan) string {
	var out []string
	for _, step := range p {
		for _, a := range step.Actions {
			out = append(out, strings.Join(a.Args, " "))
		}
	}
	return strings.Join(out, "\n")
}

func TestCacheInstallPlansUseThePackagesAndUnitsOfTheFamily(t *testing.T) {
	for _, c := range []struct {
		family        distro.Family
		redisInstall  string
		redisUnit     string
		memInstall    string
		memcachedUnit string
	}{
		{distro.Debian, "install -y redis-server", "redis-server", "install -y memcached", "memcached"},
		{distro.EL, "install redis", "redis", "install memcached", "memcached"},
	} {
		cacheFamily(t, c.family)
		if p := planArgs(RedisPlan()); !strings.Contains(p, c.redisInstall) || !strings.Contains(p, "systemctl enable --now "+c.redisUnit) {
			t.Errorf("%v redis plan: %s", c.family, p)
		}
		if p := planArgs(MemcachedPlan()); !strings.Contains(p, c.memInstall) || !strings.Contains(p, "systemctl enable --now "+c.memcachedUnit) {
			t.Errorf("%v memcached plan: %s", c.family, p)
		}
	}
}

func TestCacheRemovePlansStopAndRemoveThePackage(t *testing.T) {
	for _, c := range []struct {
		family distro.Family
		plan   func() Plan
		unit   string
		remove string
	}{
		{distro.Debian, RedisRemovePlan, "redis-server", "remove -y redis-server"},
		{distro.EL, RedisRemovePlan, "redis", "remove redis"},
		{distro.Debian, MemcachedRemovePlan, "memcached", "remove -y memcached"},
		{distro.EL, MemcachedRemovePlan, "memcached", "remove memcached"},
	} {
		cacheFamily(t, c.family)
		p := planArgs(c.plan())
		if !strings.Contains(p, "systemctl disable --now "+c.unit) || !strings.Contains(p, c.remove) {
			t.Errorf("%v remove %s: %s", c.family, c.unit, p)
		}
	}
}
