package skillTree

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

func VerifyStatusByUserId(
	namespaceName string,
	propertyId string,
	nodeModelName string,
	verifyType string,
) VerifyAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["propertyId"] = propertyId
	properties["nodeModelName"] = nodeModelName
	properties["verifyType"] = verifyType
	return VerifyAction{
		Action:  "Gs2SkillTree:VerifyStatusByUserId",
		Request: properties,
	}
}

func MarkResetByUserId(
	namespaceName string,
	propertyId string,
	expectedRevision *int64,
) ConsumeAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["propertyId"] = propertyId
	if expectedRevision != nil {
		properties["expectedRevision"] = expectedRevision
	}
	return ConsumeAction{
		Action:  "Gs2SkillTree:MarkResetByUserId",
		Request: properties,
	}
}

func MarkReleaseByUserId(
	namespaceName string,
	propertyId string,
	nodeModelNames []string,
	revertAcquireActions *[]AcquireAction,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["propertyId"] = propertyId
	properties["nodeModelNames"] = nodeModelNames
	if revertAcquireActions != nil {
		properties["revertAcquireActions"] = revertAcquireActions
	}
	return AcquireAction{
		Action:  "Gs2SkillTree:MarkReleaseByUserId",
		Request: properties,
	}
}
