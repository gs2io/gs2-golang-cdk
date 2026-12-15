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

func VerifyRankByUserId(
	namespaceName string,
	experienceName string,
	verifyType string,
	propertyId string,
	rankValue *int64,
	multiplyValueSpecifyingQuantity *bool,
	useEffectiveRank *bool,
) VerifyAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["experienceName"] = experienceName
	properties["verifyType"] = verifyType
	properties["propertyId"] = propertyId
	if rankValue != nil {
		properties["rankValue"] = rankValue
	}
	if multiplyValueSpecifyingQuantity != nil {
		properties["multiplyValueSpecifyingQuantity"] = multiplyValueSpecifyingQuantity
	}
	if useEffectiveRank != nil {
		properties["useEffectiveRank"] = useEffectiveRank
	}
	return VerifyAction{
		Action:  "Gs2Experience:VerifyRankByUserId",
		Request: properties,
	}
}

func VerifyRankCapByUserId(
	namespaceName string,
	experienceName string,
	verifyType string,
	propertyId string,
	rankCapValue int64,
	multiplyValueSpecifyingQuantity *bool,
) VerifyAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["experienceName"] = experienceName
	properties["verifyType"] = verifyType
	properties["propertyId"] = propertyId
	properties["rankCapValue"] = rankCapValue
	if multiplyValueSpecifyingQuantity != nil {
		properties["multiplyValueSpecifyingQuantity"] = multiplyValueSpecifyingQuantity
	}
	return VerifyAction{
		Action:  "Gs2Experience:VerifyRankCapByUserId",
		Request: properties,
	}
}

func SubExperienceByUserId(
	namespaceName string,
	experienceName string,
	propertyId string,
	experienceValue *int64,
	ignoreBuff *bool,
) ConsumeAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["experienceName"] = experienceName
	properties["propertyId"] = propertyId
	if experienceValue != nil {
		properties["experienceValue"] = experienceValue
	}
	if ignoreBuff != nil {
		properties["ignoreBuff"] = ignoreBuff
	}
	return ConsumeAction{
		Action:  "Gs2Experience:SubExperienceByUserId",
		Request: properties,
	}
}

func SubRankCapByUserId(
	namespaceName string,
	experienceName string,
	propertyId string,
	rankCapValue int64,
) ConsumeAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["experienceName"] = experienceName
	properties["propertyId"] = propertyId
	properties["rankCapValue"] = rankCapValue
	return ConsumeAction{
		Action:  "Gs2Experience:SubRankCapByUserId",
		Request: properties,
	}
}

func DeleteStatusByUserId(
	namespaceName string,
	experienceName string,
	propertyId string,
) ConsumeAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["experienceName"] = experienceName
	properties["propertyId"] = propertyId
	return ConsumeAction{
		Action:  "Gs2Experience:DeleteStatusByUserId",
		Request: properties,
	}
}

func AddExperienceByUserId(
	namespaceName string,
	experienceName string,
	propertyId string,
	experienceValue *int64,
	truncateExperienceWhenRankUp *bool,
	ignoreBuff *bool,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["experienceName"] = experienceName
	properties["propertyId"] = propertyId
	if experienceValue != nil {
		properties["experienceValue"] = experienceValue
	}
	if truncateExperienceWhenRankUp != nil {
		properties["truncateExperienceWhenRankUp"] = truncateExperienceWhenRankUp
	}
	if ignoreBuff != nil {
		properties["ignoreBuff"] = ignoreBuff
	}
	return AcquireAction{
		Action:  "Gs2Experience:AddExperienceByUserId",
		Request: properties,
	}
}

func SetExperienceByUserId(
	namespaceName string,
	experienceName string,
	propertyId string,
	experienceValue *int64,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["experienceName"] = experienceName
	properties["propertyId"] = propertyId
	if experienceValue != nil {
		properties["experienceValue"] = experienceValue
	}
	return AcquireAction{
		Action:  "Gs2Experience:SetExperienceByUserId",
		Request: properties,
	}
}

func AddRankCapByUserId(
	namespaceName string,
	experienceName string,
	propertyId string,
	rankCapValue int64,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["experienceName"] = experienceName
	properties["propertyId"] = propertyId
	properties["rankCapValue"] = rankCapValue
	return AcquireAction{
		Action:  "Gs2Experience:AddRankCapByUserId",
		Request: properties,
	}
}

func SetRankCapByUserId(
	namespaceName string,
	experienceName string,
	propertyId string,
	rankCapValue int64,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["experienceName"] = experienceName
	properties["propertyId"] = propertyId
	properties["rankCapValue"] = rankCapValue
	return AcquireAction{
		Action:  "Gs2Experience:SetRankCapByUserId",
		Request: properties,
	}
}

func MultiplyAcquireActionsByUserId(
	namespaceName string,
	experienceName string,
	propertyId string,
	rateName string,
	acquireActions *[]AcquireAction,
	baseRate *float32,
	useEffectiveRank *bool,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["experienceName"] = experienceName
	properties["propertyId"] = propertyId
	properties["rateName"] = rateName
	if acquireActions != nil {
		properties["acquireActions"] = acquireActions
	}
	if baseRate != nil {
		properties["baseRate"] = baseRate
	}
	if useEffectiveRank != nil {
		properties["useEffectiveRank"] = useEffectiveRank
	}
	return AcquireAction{
		Action:  "Gs2Experience:MultiplyAcquireActionsByUserId",
		Request: properties,
	}
}

func SubLevelSyncCapacityByUserId(
	namespaceName string,
	experienceName string,
	capacity int32,
) ConsumeAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["experienceName"] = experienceName
	properties["capacity"] = capacity
	return ConsumeAction{
		Action:  "Gs2Experience:SubLevelSyncCapacityByUserId",
		Request: properties,
	}
}

func AddLevelSyncCapacityByUserId(
	namespaceName string,
	experienceName string,
	capacity int32,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["experienceName"] = experienceName
	properties["capacity"] = capacity
	return AcquireAction{
		Action:  "Gs2Experience:AddLevelSyncCapacityByUserId",
		Request: properties,
	}
}

func SetLevelSyncCapacityByUserId(
	namespaceName string,
	experienceName string,
	capacity int32,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["experienceName"] = experienceName
	properties["capacity"] = capacity
	return AcquireAction{
		Action:  "Gs2Experience:SetLevelSyncCapacityByUserId",
		Request: properties,
	}
}
