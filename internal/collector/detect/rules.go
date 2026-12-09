package detect

// productRule detects a third-party AV product on macOS or Linux, where no
// central registry like Windows Security Center exists.
//
// A product counts as installed when any of Paths exists or any of Units is a
// known systemd unit. It counts as enabled when any of Processes is running
// or any of Units is active.
//
// The list starts small on purpose and must be validated against the
// products actually used in the organisation (ARCHITECTURE §12, question A).
type productRule struct {
	Name      string
	Paths     []string
	Processes []string
	Units     []string // systemd units (Linux only)
}

var darwinRules = []productRule{
	{Name: "Malwarebytes", Paths: []string{"/Applications/Malwarebytes.app"}, Processes: []string{"RTProtectionDaemon"}},
	{Name: "Sophos", Paths: []string{"/Applications/Sophos/Sophos Endpoint.app", "/Applications/Sophos Home.app"}, Processes: []string{"SophosScanD"}},
	{Name: "ESET", Paths: []string{"/Applications/ESET Endpoint Security.app", "/Applications/ESET Cyber Security.app", "/Applications/ESET Endpoint Antivirus.app"}, Processes: []string{"esets_daemon"}},
	{Name: "Bitdefender", Paths: []string{"/Applications/Bitdefender/Antivirus for Mac.app", "/Applications/Endpoint Security for Mac.app"}, Processes: []string{"BDLDaemon"}},
	{Name: "Microsoft Defender", Paths: []string{"/Applications/Microsoft Defender.app"}, Processes: []string{"wdavdaemon"}},
	{Name: "CrowdStrike Falcon", Paths: []string{"/Applications/Falcon.app"}, Processes: []string{"falcond"}},
}

var linuxRules = []productRule{
	{Name: "Microsoft Defender for Endpoint", Paths: []string{"/opt/microsoft/mdatp"}, Units: []string{"mdatp.service"}, Processes: []string{"wdavdaemon"}},
	{Name: "Sophos", Paths: []string{"/opt/sophos-spl"}, Units: []string{"sophos-spl.service", "sav-protect.service"}},
	{Name: "ESET", Paths: []string{"/opt/eset"}, Units: []string{"eea.service", "esets.service"}},
	{Name: "CrowdStrike Falcon", Paths: []string{"/opt/CrowdStrike"}, Units: []string{"falcon-sensor.service"}},
}
