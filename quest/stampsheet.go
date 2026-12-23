package quest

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

func DeleteProgressByUserId(
	namespaceName string,
	transactionId *string,
) ConsumeAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	if transactionId != nil {
		properties["transactionId"] = transactionId
	}
	return ConsumeAction{
		Action:  "Gs2Quest:DeleteProgressByUserId",
		Request: properties,
	}
}

func CreateProgressByUserId(
	namespaceName string,
	questModelId string,
	force *bool,
	config *[]Config,
	revertAcquireActions *[]AcquireAction,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["questModelId"] = questModelId
	if force != nil {
		properties["force"] = force
	}
	if config != nil {
		properties["config"] = config
	}
	if revertAcquireActions != nil {
		properties["revertAcquireActions"] = revertAcquireActions
	}
	return AcquireAction{
		Action:  "Gs2Quest:CreateProgressByUserId",
		Request: properties,
	}
}

func VerifyCompletedQuestListByUserId(
	namespaceName string,
	questGroupName string,
	questName string,
	verifyType string,
) VerifyAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["questGroupName"] = questGroupName
	properties["questName"] = questName
	properties["verifyType"] = verifyType
	return VerifyAction{
		Action:  "Gs2Quest:VerifyCompletedQuestListByUserId",
		Request: properties,
	}
}
