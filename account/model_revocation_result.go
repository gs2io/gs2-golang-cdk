package account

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

type RevocationResultTrigger string

const RevocationResultTriggerDeleteTakeOver = RevocationResultTrigger("deleteTakeOver")
const RevocationResultTriggerDeleteAccount = RevocationResultTrigger("deleteAccount")

func (p RevocationResultTrigger) Pointer() *RevocationResultTrigger {
	return &p
}

type RevocationResultStatus string

const RevocationResultStatusRevoked = RevocationResultStatus("revoked")
const RevocationResultStatusFailed = RevocationResultStatus("failed")
const RevocationResultStatusDiscarded = RevocationResultStatus("discarded")

func (p RevocationResultStatus) Pointer() *RevocationResultStatus {
	return &p
}

type RevocationResult struct {
	ScheduleKey string
	UserId      string
	Type        int32
	Trigger     RevocationResultTrigger
	Status      RevocationResultStatus
	Reason      *string
	Attempts    int32
	RequestedAt int64
	CreatedAt   int64
	ExpiresAt   int64
	Revision    *int64
}

type RevocationResultOptions struct {
	Reason   *string
	Revision *int64
}

func NewRevocationResult(
	scheduleKey string,
	userId string,
	type_ int32,
	trigger RevocationResultTrigger,
	status RevocationResultStatus,
	attempts int32,
	requestedAt int64,
	createdAt int64,
	expiresAt int64,
	options RevocationResultOptions,
) RevocationResult {
	_data := RevocationResult{
		ScheduleKey: scheduleKey,
		UserId:      userId,
		Type:        type_,
		Trigger:     trigger,
		Status:      status,
		Attempts:    attempts,
		RequestedAt: requestedAt,
		CreatedAt:   createdAt,
		ExpiresAt:   expiresAt,
		Reason:      options.Reason,
		Revision:    options.Revision,
	}
	return _data
}

func (p *RevocationResult) Properties() map[string]interface{} {
	properties := map[string]interface{}{}
	properties["ScheduleKey"] = p.ScheduleKey
	properties["UserId"] = p.UserId
	properties["Type"] = p.Type
	properties["Trigger"] = p.Trigger
	properties["Status"] = p.Status
	if p.Reason != nil {
		properties["Reason"] = p.Reason
	}
	properties["Attempts"] = p.Attempts
	properties["RequestedAt"] = p.RequestedAt
	properties["CreatedAt"] = p.CreatedAt
	properties["ExpiresAt"] = p.ExpiresAt
	if p.Revision != nil {
		properties["Revision"] = p.Revision
	}
	return properties
}
