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

type Counter struct {
	CounterName      string
	TargetId         *string
	Season           int64
	Value            int64
	ShardCount       int32
	MaxShardCount    int32
	SeenShardValues  []int64
	WriteRate        float64
	AggregatedAt     *int64
	AggregatingUntil *int64
	CreatedAt        int64
	UpdatedAt        int64
	Revision         *int64
}

type CounterOptions struct {
	TargetId         *string
	SeenShardValues  []int64
	AggregatedAt     *int64
	AggregatingUntil *int64
	Revision         *int64
}

func NewCounter(
	counterName string,
	season int64,
	value int64,
	shardCount int32,
	maxShardCount int32,
	writeRate float64,
	createdAt int64,
	updatedAt int64,
	options CounterOptions,
) Counter {
	_data := Counter{
		CounterName:      counterName,
		Season:           season,
		Value:            value,
		ShardCount:       shardCount,
		MaxShardCount:    maxShardCount,
		WriteRate:        writeRate,
		CreatedAt:        createdAt,
		UpdatedAt:        updatedAt,
		TargetId:         options.TargetId,
		SeenShardValues:  options.SeenShardValues,
		AggregatedAt:     options.AggregatedAt,
		AggregatingUntil: options.AggregatingUntil,
		Revision:         options.Revision,
	}
	return _data
}

func (p *Counter) Properties() map[string]interface{} {
	properties := map[string]interface{}{}
	properties["CounterName"] = p.CounterName
	if p.TargetId != nil {
		properties["TargetId"] = p.TargetId
	}
	properties["Season"] = p.Season
	properties["Value"] = p.Value
	properties["ShardCount"] = p.ShardCount
	properties["MaxShardCount"] = p.MaxShardCount
	properties["SeenShardValues"] = p.SeenShardValues
	properties["WriteRate"] = p.WriteRate
	if p.AggregatedAt != nil {
		properties["AggregatedAt"] = p.AggregatedAt
	}
	if p.AggregatingUntil != nil {
		properties["AggregatingUntil"] = p.AggregatingUntil
	}
	properties["CreatedAt"] = p.CreatedAt
	properties["UpdatedAt"] = p.UpdatedAt
	if p.Revision != nil {
		properties["Revision"] = p.Revision
	}
	return properties
}
