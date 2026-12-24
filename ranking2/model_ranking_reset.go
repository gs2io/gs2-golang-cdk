package ranking2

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

type RankingResetRankingType string

const RankingResetRankingTypeGlobal = RankingResetRankingType("global")
const RankingResetRankingTypeCluster = RankingResetRankingType("cluster")
const RankingResetRankingTypeSubscribe = RankingResetRankingType("subscribe")

func (p RankingResetRankingType) Pointer() *RankingResetRankingType {
	return &p
}

type RankingReset struct {
	RankingType       RankingResetRankingType
	RankingName       string
	Season            int64
	ResetAt           int64
	Generation        int32
	CleanedGeneration int32
}

type RankingResetOptions struct {
}

func NewRankingReset(
	rankingType RankingResetRankingType,
	rankingName string,
	season int64,
	resetAt int64,
	generation int32,
	cleanedGeneration int32,
	options RankingResetOptions,
) RankingReset {
	_data := RankingReset{
		RankingType:       rankingType,
		RankingName:       rankingName,
		Season:            season,
		ResetAt:           resetAt,
		Generation:        generation,
		CleanedGeneration: cleanedGeneration,
	}
	return _data
}

func (p *RankingReset) Properties() map[string]interface{} {
	properties := map[string]interface{}{}
	properties["RankingType"] = p.RankingType
	properties["RankingName"] = p.RankingName
	properties["Season"] = p.Season
	properties["ResetAt"] = p.ResetAt
	properties["Generation"] = p.Generation
	properties["CleanedGeneration"] = p.CleanedGeneration
	return properties
}
