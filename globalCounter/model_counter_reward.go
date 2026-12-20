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

type CounterReward struct {
	Threshold           int64
	AcquireActions      []AcquireAction
	MinimumContribution int64
}

type CounterRewardOptions struct {
	AcquireActions []AcquireAction
}

func NewCounterReward(
	threshold int64,
	minimumContribution int64,
	options CounterRewardOptions,
) CounterReward {
	_data := CounterReward{
		Threshold:           threshold,
		MinimumContribution: minimumContribution,
		AcquireActions:      options.AcquireActions,
	}
	return _data
}

func (p *CounterReward) Properties() map[string]interface{} {
	properties := map[string]interface{}{}
	properties["Threshold"] = p.Threshold
	{
		values := make([]map[string]interface{}, len(p.AcquireActions))
		for i, element := range p.AcquireActions {
			values[i] = element.Properties()
		}
		properties["AcquireActions"] = values
	}
	properties["MinimumContribution"] = p.MinimumContribution
	return properties
}
