package globalCounter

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

type CounterModel struct {
	Name              string
	Metadata          *string
	PerUserLimit      *int64
	ScheduleEventId   *string
	MinimumShardCount int32
	Rewards           []CounterReward
}

type CounterModelOptions struct {
	Metadata        *string
	PerUserLimit    *int64
	ScheduleEventId *string
	Rewards         []CounterReward
}

func NewCounterModel(
	name string,
	minimumShardCount int32,
	options CounterModelOptions,
) CounterModel {
	_data := CounterModel{
		Name:              name,
		MinimumShardCount: minimumShardCount,
		Metadata:          options.Metadata,
		PerUserLimit:      options.PerUserLimit,
		ScheduleEventId:   options.ScheduleEventId,
		Rewards:           options.Rewards,
	}
	return _data
}

func (p *CounterModel) Properties() map[string]interface{} {
	properties := map[string]interface{}{}
	properties["Name"] = p.Name
	if p.Metadata != nil {
		properties["Metadata"] = p.Metadata
	}
	if p.PerUserLimit != nil {
		properties["PerUserLimit"] = p.PerUserLimit
	}
	if p.ScheduleEventId != nil {
		properties["ScheduleEventId"] = p.ScheduleEventId
	}
	properties["MinimumShardCount"] = p.MinimumShardCount
	{
		values := make([]map[string]interface{}, len(p.Rewards))
		for i, element := range p.Rewards {
			values[i] = element.Properties()
		}
		properties["Rewards"] = values
	}
	return properties
}
