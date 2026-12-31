package clean

// Elevate is not needed, because no rule for Linux needs an administrator.
var Elevate func(names []string) error
