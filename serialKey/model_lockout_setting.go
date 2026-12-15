package serialKey

/*
Copyright 2016 Game Server Services, Inc. or its affiliates. All Rights
Reserved.

Licensed under the Apache License, Version 2.0 (the "License").
You may not use this file except in compliance with the License.
A copy of the License is located at

 http://www.apache.org/licenses/LICENSE-2.0

or in the "license" file accompanying this file. This file is distributed
on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either
express or implied. See the License for the specific language governing
permissions and limitations under the License.
*/

import (
	. "github.com/gs2io/gs2-golang-cdk/core"
)

var _ = AcquireAction{}

type LockoutSetting struct {
	MaxFailedAttempts     int32
	CountingPeriodMinutes int32
	LockoutMinutes        int32
}

type LockoutSettingOptions struct {
}

func NewLockoutSetting(
	maxFailedAttempts int32,
	countingPeriodMinutes int32,
	lockoutMinutes int32,
	options LockoutSettingOptions,
) LockoutSetting {
	_data := LockoutSetting{
		MaxFailedAttempts:     maxFailedAttempts,
		CountingPeriodMinutes: countingPeriodMinutes,
		LockoutMinutes:        lockoutMinutes,
	}
	return _data
}

func (p *LockoutSetting) Properties() map[string]interface{} {
	properties := map[string]interface{}{}
	properties["MaxFailedAttempts"] = p.MaxFailedAttempts
	properties["CountingPeriodMinutes"] = p.CountingPeriodMinutes
	properties["LockoutMinutes"] = p.LockoutMinutes
	return properties
}
