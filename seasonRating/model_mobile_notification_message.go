package seasonRating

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

type MobileNotificationMessage struct {
	Locale  *string
	Title   *string
	Message *string
}

type MobileNotificationMessageOptions struct {
	Locale  *string
	Title   *string
	Message *string
}

func NewMobileNotificationMessage(
	options MobileNotificationMessageOptions,
) MobileNotificationMessage {
	_data := MobileNotificationMessage{
		Locale:  options.Locale,
		Title:   options.Title,
		Message: options.Message,
	}
	return _data
}

func (p *MobileNotificationMessage) Properties() map[string]interface{} {
	properties := map[string]interface{}{}
	if p.Locale != nil {
		properties["Locale"] = p.Locale
	}
	if p.Title != nil {
		properties["Title"] = p.Title
	}
	if p.Message != nil {
		properties["Message"] = p.Message
	}
	return properties
}
