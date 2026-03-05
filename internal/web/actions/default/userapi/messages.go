package userapi

import (
	"github.com/TeaOSLab/EdgeAdmin/internal/configloaders"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
)

type ListMessagesAction struct {
	UserAPIAction
}

func (a *ListMessagesAction) RunGet(params struct{}) {
	if !a.RequireFeature(configloaders.ShowMessages(), "messages") {
		return
	}

	offset := a.int64Param("offset")
	size := a.int64Param("size")
	if size <= 0 {
		size = 20
	}

	countResp, err := a.RPC().MessageRPC().CountUnreadMessages(a.UserContext(), &pb.CountUnreadMessagesRequest{})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	listResp, err := a.RPC().MessageRPC().ListUnreadMessages(a.UserContext(), &pb.ListUnreadMessagesRequest{
		Offset: offset,
		Size:   size,
	})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	messages := make([]map[string]any, 0, len(listResp.Messages))
	for _, message := range listResp.Messages {
		messages = append(messages, serializeMessage(message))
	}

	a.SuccessJSON(map[string]any{
		"countUnread": countResp.Count,
		"messages":    messages,
	})
}

type ReadMessagesAction struct {
	UserAPIAction
}

func (a *ReadMessagesAction) RunPost(params struct{}) {
	if !a.RequireFeature(configloaders.ShowMessages(), "messages") {
		return
	}

	messageIds := a.int64SliceParam("messageIds")
	if len(messageIds) == 0 {
		messageId := a.int64Param("messageId")
		if messageId > 0 {
			messageIds = []int64{messageId}
		}
	}

	for _, messageId := range messageIds {
		_, err := a.RPC().MessageRPC().UpdateMessageRead(a.UserContext(), &pb.UpdateMessageReadRequest{
			MessageId: messageId,
			IsRead:    true,
		})
		if err != nil {
			a.ErrorJSON(err)
			return
		}
	}

	a.SuccessJSON(map[string]any{
		"read":       true,
		"messageIds": messageIds,
	})
}

type ReadAllMessagesAction struct {
	UserAPIAction
}

func (a *ReadAllMessagesAction) RunPost(params struct{}) {
	if !a.RequireFeature(configloaders.ShowMessages(), "messages") {
		return
	}

	_, err := a.RPC().MessageRPC().UpdateAllMessagesRead(a.UserContext(), &pb.UpdateAllMessagesReadRequest{})
	if err != nil {
		a.ErrorJSON(err)
		return
	}

	a.SuccessJSON(map[string]any{
		"readAll": true,
	})
}
