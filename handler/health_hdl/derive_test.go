/*
 * Copyright 2026 InfAI (CC SES)
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *    http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package health_hdl

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestDeriveHealth(t *testing.T) {
	now := time.Date(2026, 10, 27, 14, 0, 0, 0, time.UTC)
	timeout := time.Hour
	okCore := func() *coreInfo {
		return &coreInfo{State: 1, Services: []coreService{{Name: "a", Ok: true}}}
	}
	cases := []struct {
		name          string
		modules       *modulesInfo
		modulesFailed bool
		core          *coreInfo
		coreFailed    bool
		autoUpdate    *autoUpdateInfo
		state         int
		reasons       []string
	}{
		{name: "healthy", modules: &modulesInfo{}, core: okCore(), state: 1, reasons: []string{}},
		{name: "old core ignored", modules: &modulesInfo{}, state: 1, reasons: []string{}},
		{name: "old core with unhealthy module", modules: &modulesInfo{Deployments: []deploymentInfo{{ModuleId: "m"}}}, state: 2, reasons: []string{"module m: unhealthy"}},
		{
			name:    "module with restarts and error",
			modules: &modulesInfo{Deployments: []deploymentInfo{{ModuleId: "github.com/x/y", Restarts: 4, LastError: "boom"}}},
			core:    okCore(),
			state:   2,
			reasons: []string{"module github.com/x/y: unhealthy, 4 restarts, last error: boom"},
		},
		{
			name:    "core state unhealthy with service",
			modules: &modulesInfo{},
			core:    &coreInfo{State: 2, Services: []coreService{{Name: "b", Ok: false}, {Name: "a", Ok: true}}},
			state:   2,
			reasons: []string{"core service b not ok"},
		},
		{
			name:    "core state unhealthy without service",
			modules: &modulesInfo{},
			core:    &coreInfo{State: 2},
			state:   2,
			reasons: []string{"core unhealthy"},
		},
		{
			name:    "failed update",
			modules: &modulesInfo{},
			core:    &coreInfo{State: 1, Update: &updateInfo{FromVersion: "v0.31.1", ToVersion: "v0.32.0", Result: "failed", Step: "updating binaries"}},
			state:   2,
			reasons: []string{"update v0.31.1 -> v0.32.0 failed at updating binaries"},
		},
		{
			name:    "failed update the core was restored from since",
			modules: &modulesInfo{},
			core:    &coreInfo{State: 1, Update: &updateInfo{FromVersion: "a", ToVersion: "b", Result: "failed", Step: "starting b", Restored: true}},
			state:   1,
			reasons: []string{},
		},
		{
			name:    "restored, but a core service not ok",
			modules: &modulesInfo{},
			core:    &coreInfo{State: 2, Services: []coreService{{Name: "s"}}, Update: &updateInfo{FromVersion: "a", ToVersion: "b", Result: "failed", Restored: true}},
			state:   2,
			reasons: []string{"core service s not ok"},
		},
		{
			name:    "failed update without step",
			modules: &modulesInfo{},
			core:    &coreInfo{State: 1, Update: &updateInfo{FromVersion: "a", ToVersion: "b", Result: "failed"}},
			state:   2,
			reasons: []string{"update a -> b failed"},
		},
		{
			name:    "successful update",
			modules: &modulesInfo{},
			core:    &coreInfo{State: 1, Update: &updateInfo{Result: "success", Started: "2020-01-01T00:00:00Z"}},
			state:   1,
			reasons: []string{},
		},
		{
			name:    "running update within timeout hides stopped services",
			modules: &modulesInfo{Deployments: []deploymentInfo{{ModuleId: "m"}}},
			core:    &coreInfo{State: 2, Services: []coreService{{Name: "a"}}, Update: &updateInfo{Result: "running", Started: now.Add(-10 * time.Minute).Format(time.RFC3339)}},
			state:   0,
			reasons: []string{},
		},
		{
			name:    "update reason before core and module reasons",
			modules: &modulesInfo{Deployments: []deploymentInfo{{ModuleId: "a"}}},
			core:    &coreInfo{State: 2, Services: []coreService{{Name: "s"}}, Update: &updateInfo{FromVersion: "x", ToVersion: "y", Result: "failed"}},
			state:   2,
			reasons: []string{"update x -> y failed", "core service s not ok", "module a: unhealthy"},
		},
		{
			name:    "running update within timeout",
			modules: &modulesInfo{},
			core:    &coreInfo{State: 1, Update: &updateInfo{Result: "running", Started: now.Add(-59 * time.Minute).Format(time.RFC3339)}},
			state:   0,
			reasons: []string{},
		},
		{
			name:    "running update at timeout boundary",
			modules: &modulesInfo{},
			core:    &coreInfo{State: 1, Update: &updateInfo{Result: "running", Started: now.Add(-time.Hour).Format(time.RFC3339)}},
			state:   0,
			reasons: []string{},
		},
		{
			name:    "stuck update",
			modules: &modulesInfo{},
			core:    &coreInfo{State: 1, Update: &updateInfo{FromVersion: "a", ToVersion: "b", Result: "running", Started: "2026-10-27T12:00:00Z"}},
			state:   2,
			reasons: []string{"update a -> b running since 2026-10-27T12:00:00Z"},
		},
		{
			name:    "running update with unparseable start",
			modules: &modulesInfo{},
			core:    &coreInfo{State: 1, Update: &updateInfo{Result: "running", Started: "yesterday"}},
			state:   0,
			reasons: []string{},
		},
		{name: "modules failed", modulesFailed: true, core: okCore(), state: 0, reasons: []string{}},
		{name: "core failed", modules: &modulesInfo{}, coreFailed: true, state: 0, reasons: []string{}},
		{name: "both failed", modulesFailed: true, coreFailed: true, state: 0, reasons: []string{}},
		{name: "core undetermined", modules: &modulesInfo{}, core: &coreInfo{State: 0}, state: 0, reasons: []string{}},
		{
			name:          "modules failed, core unhealthy",
			modulesFailed: true,
			core:          &coreInfo{State: 1, Services: []coreService{{Name: "a"}}},
			state:         2,
			reasons:       []string{"core service a not ok"},
		},
		{
			name:       "core failed, module unhealthy",
			modules:    &modulesInfo{Deployments: []deploymentInfo{{ModuleId: "m", Restarts: 1}}},
			coreFailed: true,
			state:      2,
			reasons:    []string{"module m: unhealthy, 1 restarts"},
		},
		{
			name:       "auto-update failed module",
			modules:    &modulesInfo{},
			core:       okCore(),
			autoUpdate: autoUpdateFailedRun("github.com/x/y", "boom"),
			state:      2,
			reasons:    []string{"auto-update of github.com/x/y failed: boom"},
		},
		{
			name:       "auto-update failed modules sorted",
			modules:    &modulesInfo{},
			core:       okCore(),
			autoUpdate: autoUpdateFailedRun("z", "e1", "a", "e2"),
			state:      2,
			reasons:    []string{"auto-update of a failed: e2", "auto-update of z failed: e1"},
		},
		{
			name:       "auto-update disabled with old failed run",
			modules:    &modulesInfo{},
			core:       okCore(),
			autoUpdate: &autoUpdateInfo{Enabled: false, LastRun: &autoUpdateRun{Failed: []autoUpdateFailed{{Id: "m", Error: "e"}}}},
			state:      1,
			reasons:    []string{},
		},
		{
			name:       "auto-update enabled without run",
			modules:    &modulesInfo{},
			core:       okCore(),
			autoUpdate: &autoUpdateInfo{Enabled: true},
			state:      1,
			reasons:    []string{},
		},
		{
			name:       "auto-update enabled, run without failures",
			modules:    &modulesInfo{},
			core:       okCore(),
			autoUpdate: &autoUpdateInfo{Enabled: true, LastRun: &autoUpdateRun{}},
			state:      1,
			reasons:    []string{},
		},
		{
			name:    "auto-update status unavailable adds nothing",
			modules: &modulesInfo{},
			core:    okCore(),
			state:   1,
			reasons: []string{},
		},
		{
			name:       "auto-update reasons between core and module",
			modules:    &modulesInfo{Deployments: []deploymentInfo{{ModuleId: "m"}}},
			core:       &coreInfo{State: 1, Services: []coreService{{Name: "b", Ok: false}}},
			autoUpdate: autoUpdateFailedRun("x", "e"),
			state:      2,
			reasons:    []string{"core service b not ok", "auto-update of x failed: e", "module m: unhealthy"},
		},
		{
			name:    "reasons sorted",
			modules: &modulesInfo{Deployments: []deploymentInfo{{ModuleId: "z"}, {ModuleId: "a"}}},
			core:    okCore(),
			state:   2,
			reasons: []string{"module a: unhealthy", "module z: unhealthy"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			state, reasons, _ := deriveHealth(c.modules, c.modulesFailed, c.core, c.coreFailed, c.autoUpdate, now, timeout)
			if state != c.state {
				t.Errorf("expected state %d, got %d", c.state, state)
			}
			if !reflect.DeepEqual(reasons, c.reasons) {
				t.Errorf("expected reasons %q, got %q", c.reasons, reasons)
			}
		})
	}
}

func autoUpdateFailedRun(idErr ...string) *autoUpdateInfo {
	run := &autoUpdateRun{}
	for i := 0; i+1 < len(idErr); i += 2 {
		run.Failed = append(run.Failed, autoUpdateFailed{Id: idErr[i], Error: idErr[i+1]})
	}
	return &autoUpdateInfo{Enabled: true, LastRun: run}
}

func TestDeriveHealthReasonLimits(t *testing.T) {
	var deployments []deploymentInfo
	for i := 0; i < 30; i++ {
		deployments = append(deployments, deploymentInfo{ModuleId: fmt.Sprintf("m%02d", i), LastError: strings.Repeat("ä", 500)})
	}
	state, reasons, _ := deriveHealth(&modulesInfo{Deployments: deployments}, false, nil, false, nil, time.Now(), time.Hour)
	if state != 2 {
		t.Fatal(state)
	}
	if len(reasons) != 20 {
		t.Fatalf("expected 20 reasons, got %d", len(reasons))
	}
	if !strings.HasPrefix(reasons[0], "module m00") || !strings.HasPrefix(reasons[19], "module m19") {
		t.Errorf("unexpected selection: %q ... %q", reasons[0][:12], reasons[19][:12])
	}
	for _, r := range reasons {
		if n := len([]rune(r)); n != 200 {
			t.Errorf("expected 200 characters, got %d", n)
		}
	}
}

func TestMarshalReportSizeCap(t *testing.T) {
	big := json.RawMessage(`"` + strings.Repeat("x", 61*1024) + `"`)
	small := json.RawMessage(`{"state":1}`)
	t.Run("within limit", func(t *testing.T) {
		data, err := marshalReport(Report{Reasons: []string{}, Core: small, Modules: small})
		if err != nil {
			t.Fatal(err)
		}
		var r Report
		if err = json.Unmarshal(data, &r); err != nil {
			t.Fatal(err)
		}
		if r.Core == nil || r.Modules == nil || r.ModulesError != "" || r.CoreError != "" {
			t.Errorf("unexpected report %s", data)
		}
	})
	t.Run("modules dropped first", func(t *testing.T) {
		data, err := marshalReport(Report{Reasons: []string{"r"}, Core: small, Modules: big, State: 2})
		if err != nil {
			t.Fatal(err)
		}
		var r Report
		if err = json.Unmarshal(data, &r); err != nil {
			t.Fatal(err)
		}
		if r.Modules != nil && string(r.Modules) != "null" {
			t.Errorf("modules not dropped: %s", r.Modules)
		}
		if r.ModulesError != omittedTooLarge {
			t.Errorf("unexpected modules_error %q", r.ModulesError)
		}
		if string(r.Core) != string(small) || r.CoreError != "" {
			t.Errorf("core must stay: %s %q", r.Core, r.CoreError)
		}
		if len(r.Reasons) != 1 {
			t.Errorf("reasons must stay: %q", r.Reasons)
		}
	})
	t.Run("core dropped too", func(t *testing.T) {
		data, err := marshalReport(Report{Reasons: []string{}, Core: big, Modules: big})
		if err != nil {
			t.Fatal(err)
		}
		if len(data) > maxReportSize {
			t.Errorf("report still too large: %d", len(data))
		}
		var r Report
		if err = json.Unmarshal(data, &r); err != nil {
			t.Fatal(err)
		}
		if r.ModulesError != omittedTooLarge || r.CoreError != omittedTooLarge {
			t.Errorf("unexpected errors %q %q", r.ModulesError, r.CoreError)
		}
	})
	t.Run("module versions dropped last", func(t *testing.T) {
		versions := []ModuleVersion{{Id: "a"}}
		data, err := marshalReport(Report{Reasons: []string{}, Core: small, Modules: big, ModuleVersions: versions})
		if err != nil {
			t.Fatal(err)
		}
		var r Report
		if err = json.Unmarshal(data, &r); err != nil {
			t.Fatal(err)
		}
		if r.ModulesError != omittedTooLarge || r.CoreError != "" || r.ModuleVersionsError != "" || len(r.ModuleVersions) != 1 {
			t.Errorf("only modules may be dropped: %s", data)
		}
		data, err = marshalReport(Report{Reasons: []string{}, Core: big, Modules: big, ModuleVersions: versions})
		if err != nil {
			t.Fatal(err)
		}
		r = Report{}
		if err = json.Unmarshal(data, &r); err != nil {
			t.Fatal(err)
		}
		if r.ModulesError != omittedTooLarge || r.CoreError != omittedTooLarge || r.ModuleVersionsError != "" || len(r.ModuleVersions) != 1 {
			t.Errorf("module versions must stay while dropping core helps: %s", data)
		}
	})
	t.Run("module versions dropped if still too large", func(t *testing.T) {
		var versions []ModuleVersion
		for i := 0; i < 1000; i++ {
			versions = append(versions, ModuleVersion{Id: fmt.Sprintf("m%04d", i), Name: strings.Repeat("n", 100)})
		}
		data, err := marshalReport(Report{Reasons: []string{}, Core: big, Modules: big, ModuleVersions: versions})
		if err != nil {
			t.Fatal(err)
		}
		if len(data) > maxReportSize {
			t.Errorf("report still too large: %d", len(data))
		}
		var r Report
		if err = json.Unmarshal(data, &r); err != nil {
			t.Fatal(err)
		}
		if r.ModulesError != omittedTooLarge || r.CoreError != omittedTooLarge || r.ModuleVersionsError != omittedTooLarge || r.ModuleVersions != nil {
			t.Errorf("unexpected report %s", data)
		}
	})
	t.Run("auto-update dropped after core, before module versions", func(t *testing.T) {
		au := json.RawMessage(`{"enabled":true}`)
		versions := []ModuleVersion{{Id: "a"}}
		data, err := marshalReport(Report{Reasons: []string{}, Core: big, Modules: big, AutoUpdate: au, ModuleVersions: versions})
		if err != nil {
			t.Fatal(err)
		}
		var r Report
		if err = json.Unmarshal(data, &r); err != nil {
			t.Fatal(err)
		}
		if r.CoreError != omittedTooLarge || r.AutoUpdateError != "" || string(r.AutoUpdate) != string(au) || len(r.ModuleVersions) != 1 {
			t.Errorf("auto-update must stay while dropping core helps: %s", data)
		}
		data, err = marshalReport(Report{Reasons: []string{}, Core: big, Modules: big, AutoUpdate: big, ModuleVersions: versions})
		if err != nil {
			t.Fatal(err)
		}
		r = Report{}
		if err = json.Unmarshal(data, &r); err != nil {
			t.Fatal(err)
		}
		if r.AutoUpdateError != omittedTooLarge || (r.AutoUpdate != nil && string(r.AutoUpdate) != "null") || r.ModuleVersionsError != "" || len(r.ModuleVersions) != 1 {
			t.Errorf("auto-update must be dropped before module versions: %s", data)
		}
	})
	t.Run("only core too large", func(t *testing.T) {
		data, err := marshalReport(Report{Reasons: []string{}, Core: big, Modules: small})
		if err != nil {
			t.Fatal(err)
		}
		var r Report
		if err = json.Unmarshal(data, &r); err != nil {
			t.Fatal(err)
		}
		if r.ModulesError != omittedTooLarge || r.CoreError != omittedTooLarge {
			t.Errorf("unexpected errors %q %q", r.ModulesError, r.CoreError)
		}
	})
}

func TestDeriveHealthUpdateReasonSurvivesCap(t *testing.T) {
	var deployments []deploymentInfo
	for i := 0; i < 30; i++ {
		deployments = append(deployments, deploymentInfo{ModuleId: fmt.Sprintf("m%02d", i)})
	}
	core := &coreInfo{State: 1, Update: &updateInfo{FromVersion: "a", ToVersion: "b", Result: "failed", Step: "starting components"}}
	_, reasons, _ := deriveHealth(&modulesInfo{Deployments: deployments}, false, core, false, nil, time.Now(), time.Hour)
	if len(reasons) != 20 || reasons[0] != "update a -> b failed at starting components" {
		t.Errorf("expected the update reason first within the cap, got %d reasons starting with %q", len(reasons), reasons[0])
	}
}

func TestDeriveHealthAutoUpdateReasonOrderUnderCap(t *testing.T) {
	var deployments []deploymentInfo
	for i := 0; i < 30; i++ {
		deployments = append(deployments, deploymentInfo{ModuleId: fmt.Sprintf("m%02d", i)})
	}
	core := &coreInfo{State: 1, Update: &updateInfo{FromVersion: "a", ToVersion: "b", Result: "failed"}}
	_, reasons, _ := deriveHealth(&modulesInfo{Deployments: deployments}, false, core, false, autoUpdateFailedRun("x", "e"), time.Now(), time.Hour)
	if len(reasons) != 20 || reasons[0] != "update a -> b failed" || reasons[1] != "auto-update of x failed: e" {
		t.Errorf("expected core update reason first, auto-update second within the cap, got %q", reasons[:2])
	}
}

func TestDeriveHealthAutoUpdateReasonTruncated(t *testing.T) {
	_, reasons, _ := deriveHealth(&modulesInfo{}, false, nil, false, autoUpdateFailedRun("x", strings.Repeat("ä", 500)), time.Now(), time.Hour)
	if len(reasons) != 1 || len([]rune(reasons[0])) != 200 {
		t.Errorf("expected one reason of 200 characters, got %q", reasons)
	}
}

func TestDeriveHealthKeysIgnoreVolatileDetails(t *testing.T) {
	_, reasons1, keys1 := deriveHealth(&modulesInfo{Deployments: []deploymentInfo{{ModuleId: "m", Restarts: 4, LastError: "x"}}}, false, nil, false, nil, time.Now(), time.Hour)
	_, reasons2, keys2 := deriveHealth(&modulesInfo{Deployments: []deploymentInfo{{ModuleId: "m", Restarts: 9, LastError: "y"}}}, false, nil, false, nil, time.Now(), time.Hour)
	if reflect.DeepEqual(reasons1, reasons2) {
		t.Fatalf("reasons must carry the details: %q", reasons1)
	}
	if !reflect.DeepEqual(keys1, keys2) || !reflect.DeepEqual(keys1, []string{"module m: unhealthy"}) {
		t.Errorf("keys must not depend on restarts or last error: %q vs %q", keys1, keys2)
	}
}

func TestModuleVersions(t *testing.T) {
	in := []repoModule{
		{Id: "b", Name: "B", IsInstalled: true, InstalledVariant: &installedVariant{Source: "s", Channel: "stable", Version: "v1", NextVersion: "v2"}},
		{Id: "x", Name: "X", IsInstalled: false, InstalledVariant: &installedVariant{Version: "v9"}},
		{Id: "a", Name: "A", IsInstalled: true, InstalledVariant: &installedVariant{Source: "t", Channel: "dev", Version: "v3"}},
		{Id: "c", Name: "C", IsInstalled: true},
	}
	want := []ModuleVersion{
		{Id: "a", Name: "A", Source: "t", Channel: "dev", Version: "v3", NextVersion: ""},
		{Id: "b", Name: "B", Source: "s", Channel: "stable", Version: "v1", NextVersion: "v2"},
		{Id: "c", Name: "C"},
	}
	if got := moduleVersions(in); !reflect.DeepEqual(got, want) {
		t.Errorf("expected %v, got %v", want, got)
	}
	if got := moduleVersions(nil); got == nil || len(got) != 0 {
		t.Errorf("expected an empty non-nil list, got %#v", got)
	}
}

func TestDeriveHealthOutput(t *testing.T) {
	derive := func(containers ...containerInfo) ([]string, []string) {
		_, reasons, keys := deriveHealth(&modulesInfo{Deployments: []deploymentInfo{{ModuleId: "m", Restarts: 2, LastError: "boom", Containers: containers}}}, false, nil, false, nil, time.Now(), time.Hour)
		return reasons, keys
	}
	t.Run("suffix after restarts and last error", func(t *testing.T) {
		reasons, keys := derive(containerInfo{Reference: "a", HealthOutput: "connection refused"})
		if !reflect.DeepEqual(reasons, []string{"module m: unhealthy, 2 restarts, last error: boom, health check: connection refused"}) {
			t.Errorf("unexpected reasons %q", reasons)
		}
		if !reflect.DeepEqual(keys, []string{"module m: unhealthy"}) {
			t.Errorf("key must not carry the output: %q", keys)
		}
	})
	t.Run("multi-line output collapses", func(t *testing.T) {
		reasons, _ := derive(containerInfo{HealthOutput: "line one\n\n  line\ttwo \r\n"})
		if !strings.HasSuffix(reasons[0], ", health check: line one line two") {
			t.Errorf("unexpected reasons %q", reasons)
		}
	})
	t.Run("first container with output", func(t *testing.T) {
		reasons, _ := derive(containerInfo{Reference: "a"}, containerInfo{Reference: "b", HealthOutput: "second"}, containerInfo{Reference: "c", HealthOutput: "third"})
		if !strings.HasSuffix(reasons[0], ", health check: second") {
			t.Errorf("unexpected reasons %q", reasons)
		}
	})
	t.Run("no output no suffix", func(t *testing.T) {
		reasons, _ := derive(containerInfo{Reference: "a", HealthOutput: " \n"})
		if strings.Contains(reasons[0], "health check") {
			t.Errorf("unexpected suffix %q", reasons)
		}
	})
	t.Run("truncation still applies", func(t *testing.T) {
		reasons, _ := derive(containerInfo{HealthOutput: strings.Repeat("x", 500)})
		if n := len([]rune(reasons[0])); n != 200 {
			t.Errorf("expected 200 characters, got %d", n)
		}
	})
	t.Run("parsed from module-manager json", func(t *testing.T) {
		var m modulesInfo
		if err := json.Unmarshal([]byte(`{"deployments":[{"module_id":"m","containers":[{"reference":"r","state":"running","health":"unhealthy","health_output":"x"}]}]}`), &m); err != nil {
			t.Fatal(err)
		}
		if got := m.Deployments[0].Containers[0]; got != (containerInfo{Reference: "r", State: "running", Health: "unhealthy", HealthOutput: "x"}) {
			t.Errorf("unexpected container %+v", got)
		}
	})
}
