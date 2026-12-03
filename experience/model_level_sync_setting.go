package experience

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

type LevelSyncSettingExceedRankCap string

const LevelSyncSettingExceedRankCapEnable = LevelSyncSettingExceedRankCap("enable")
const LevelSyncSettingExceedRankCapDisable = LevelSyncSettingExceedRankCap("disable")

func (p LevelSyncSettingExceedRankCap) Pointer() *LevelSyncSettingExceedRankCap {
	return &p
}

type LevelSyncSetting struct {
	SourceCount     int32
	InitialCapacity int32
	MaxCapacity     int32
	ExceedRankCap   LevelSyncSettingExceedRankCap
}

type LevelSyncSettingOptions struct {
}

func NewLevelSyncSetting(
	sourceCount int32,
	initialCapacity int32,
	maxCapacity int32,
	exceedRankCap LevelSyncSettingExceedRankCap,
	options LevelSyncSettingOptions,
) LevelSyncSetting {
	_data := LevelSyncSetting{
		SourceCount:     sourceCount,
		InitialCapacity: initialCapacity,
		MaxCapacity:     maxCapacity,
		ExceedRankCap:   exceedRankCap,
	}
	return _data
}

func (p *LevelSyncSetting) Properties() map[string]interface{} {
	properties := map[string]interface{}{}
	properties["SourceCount"] = p.SourceCount
	properties["InitialCapacity"] = p.InitialCapacity
	properties["MaxCapacity"] = p.MaxCapacity
	properties["ExceedRankCap"] = p.ExceedRankCap
	return properties
}
