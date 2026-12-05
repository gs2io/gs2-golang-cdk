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

type GlobalRankingModelRef struct {
	NamespaceName string
	RankingName   string
}

func (p *GlobalRankingModelRef) DeleteGlobalRankingReceivedReward(
	season int64,
) AcquireAction {
	return DeleteGlobalRankingReceivedRewardByUserId(
		p.NamespaceName,
		p.RankingName,
		season,
	)
}

func (p *GlobalRankingModelRef) CreateGlobalRankingReceivedReward(
	season *int64,
) ConsumeAction {
	return CreateGlobalRankingReceivedRewardByUserId(
		p.NamespaceName,
		p.RankingName,
		season,
	)
}

func (p *GlobalRankingModelRef) VerifyGlobalRankingScore(
	verifyType string,
	score int64,
	season *int64,
	multiplyValueSpecifyingQuantity *bool,
) VerifyAction {
	return VerifyGlobalRankingScoreByUserId(
		p.NamespaceName,
		p.RankingName,
		verifyType,
		score,
		season,
		multiplyValueSpecifyingQuantity,
	)
}

func (p *GlobalRankingModelRef) Grn() string {
	return NewJoin(
		":",
		[]string{
			"grn",
			"gs2",
			NewGetAttrRegion().String(),
			NewGetAttrOwnerId().String(),
			"ranking2",
			p.NamespaceName,
			"global",
			p.RankingName,
		},
	).String()
}

func (p *GlobalRankingModelRef) GrnPointer() *string {
	grn := p.Grn()
	return &grn
}
