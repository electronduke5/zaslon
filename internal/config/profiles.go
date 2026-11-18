package config

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// A Profile is a named set of rules ("Work: NL only", "Personal: any EU
// country") to switch between in one click. The rules in force always live in
// Allow and AppRules; switching stores them into the active profile and loads
// the chosen one, so an IP allowed while in one profile stays with it.
type Profile struct {
	Name     string           `yaml:"name"`
	Allow    Allow            `yaml:"allow"`
	AppRules map[string]Allow `yaml:"app_rules"`
}

const maxProfileName = 40

var (
	ErrProfileName   = errors.New("profile name: 1 to 40 characters")
	ErrNoSuchProfile = errors.New("no such profile")
	ErrProfileExists = errors.New("a profile with this name already exists")
)

func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxProfileName {
		return "", ErrProfileName
	}
	return name, nil
}

// ProfileIndex finds a profile by name, ignoring case; -1 if there is none.
func (c *Config) ProfileIndex(name string) int {
	for i, p := range c.Profiles {
		if strings.EqualFold(p.Name, strings.TrimSpace(name)) {
			return i
		}
	}
	return -1
}

func cloneAllow(a Allow) Allow {
	return Allow{IPs: append([]string(nil), a.IPs...), Countries: append([]string(nil), a.Countries...)}
}

func cloneRules(m map[string]Allow) map[string]Allow {
	out := make(map[string]Allow, len(m))
	for k, a := range m {
		out[k] = cloneAllow(a)
	}
	return out
}

// storeActive writes the rules in force back into the active profile.
func (c *Config) storeActive() {
	if i := c.ProfileIndex(c.ActiveProfile); i >= 0 {
		c.Profiles[i].Allow = cloneAllow(c.Allow)
		c.Profiles[i].AppRules = cloneRules(c.AppRules)
	}
}

// SaveProfile stores the rules in force under name (a new profile, or the
// same name again to update it) and makes it the active one.
func (c *Config) SaveProfile(name string) error {
	name, err := cleanName(name)
	if err != nil {
		return err
	}
	p := Profile{Name: name, Allow: cloneAllow(c.Allow), AppRules: cloneRules(c.AppRules)}
	if i := c.ProfileIndex(name); i >= 0 {
		p.Name = c.Profiles[i].Name
		c.Profiles[i] = p
	} else {
		c.Profiles = append(c.Profiles, p)
	}
	c.ActiveProfile = p.Name
	return nil
}

// SwitchProfile makes name the rules in force.
func (c *Config) SwitchProfile(name string) error {
	i := c.ProfileIndex(name)
	if i < 0 {
		return ErrNoSuchProfile
	}
	c.storeActive()
	p := c.Profiles[i]
	c.Allow = cloneAllow(p.Allow)
	c.AppRules = cloneRules(p.AppRules)
	c.ActiveProfile = p.Name
	return nil
}

// RenameProfile changes a profile's name.
func (c *Config) RenameProfile(old, name string) error {
	i := c.ProfileIndex(old)
	if i < 0 {
		return ErrNoSuchProfile
	}
	name, err := cleanName(name)
	if err != nil {
		return err
	}
	if j := c.ProfileIndex(name); j >= 0 && j != i {
		return ErrProfileExists
	}
	if c.ActiveProfile == c.Profiles[i].Name {
		c.ActiveProfile = name
	}
	c.Profiles[i].Name = name
	return nil
}

// DeleteProfile removes a profile; the rules in force stay as they are.
func (c *Config) DeleteProfile(name string) error {
	i := c.ProfileIndex(name)
	if i < 0 {
		return ErrNoSuchProfile
	}
	if c.ActiveProfile == c.Profiles[i].Name {
		c.ActiveProfile = ""
	}
	c.Profiles = append(c.Profiles[:i], c.Profiles[i+1:]...)
	return nil
}

func (c *Config) normalizeProfiles() error {
	seen := map[string]bool{}
	for i := range c.Profiles {
		p := &c.Profiles[i]
		name, err := cleanName(p.Name)
		if err != nil {
			return err
		}
		if seen[strings.ToLower(name)] {
			return ErrProfileExists
		}
		seen[strings.ToLower(name)] = true
		p.Name = name
		for j, cc := range p.Allow.Countries {
			p.Allow.Countries[j] = strings.ToUpper(strings.TrimSpace(cc))
		}
		for k, a := range p.AppRules {
			for j, cc := range a.Countries {
				a.Countries[j] = strings.ToUpper(strings.TrimSpace(cc))
			}
			p.AppRules[k] = a
		}
		for _, s := range p.Allow.IPs {
			if _, err := ParseIPOrNet(s); err != nil {
				return err
			}
		}
	}
	if c.ProfileIndex(c.ActiveProfile) < 0 {
		c.ActiveProfile = ""
	}
	return nil
}
