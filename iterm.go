package main

import (
	"fmt"

	iterm2api "marwan.io/iterm2/api"
	iterm2client "marwan.io/iterm2/client"
)

type app struct {
	c *iterm2client.Client
}
type TabInfo struct {
	WindowId  *string
	TabId     *int32
	SessionId *string
}

func runCommandInIterm(client *iterm2client.Client, text string) error {
	ctr, err := createItermTab(client)
	if err != nil {
		return err
	}
	err = sendText(client, ctr, text)
	if err != nil {
		return err
	}
	err = raiseWindow(client, ctr)
	if err != nil {
		return err
	}
	return nil
}

func createItermTab(client *iterm2client.Client) (*iterm2api.CreateTabResponse, error) {
	resp, err := client.Call(&iterm2api.ClientOriginatedMessage{
		Submessage: &iterm2api.ClientOriginatedMessage_CreateTabRequest{
			CreateTabRequest: &iterm2api.CreateTabRequest{
				// Command: str(fmt.Sprintf("\"%s\"", strings.ReplaceAll(command, "\\", "\\\\"))),
				// CustomProfileProperties: []*iterm2api.ProfileProperty{
				// 	&iterm2api.ProfileProperty{
				// 		Key:       str("Command"),
				// 		JsonValue: str(fmt.Sprintf("\"%s\"", strings.ReplaceAll(command, "\\", "\\\\"))),
				// 	},
				// },
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("could not create window tab: %w", err)
	}
	ctr := resp.GetCreateTabResponse()
	if ctr.GetStatus() != iterm2api.CreateTabResponse_OK {
		return nil, fmt.Errorf("unexpected window tab status: %s", ctr.GetStatus())
	}
	return ctr, nil
}
func sendText(client *iterm2client.Client, ctr *iterm2api.CreateTabResponse, text string) error {
	resp, err := client.Call(&iterm2api.ClientOriginatedMessage{
		Submessage: &iterm2api.ClientOriginatedMessage_SendTextRequest{
			SendTextRequest: &iterm2api.SendTextRequest{
				Session: ctr.SessionId,
				Text:    str(text),
			},
		},
	})
	if err != nil {
		return fmt.Errorf("error sending text to session %q: %w", ctr.SessionId, err)
	}
	if status := resp.GetSendTextResponse().GetStatus(); status != iterm2api.SendTextResponse_OK {
		return fmt.Errorf("unexpected status for session %q: %s", *ctr.SessionId, status)
	}
	return nil
}
func raiseWindow(client *iterm2client.Client, ctr *iterm2api.CreateTabResponse) error {
	resp, err := client.Call(&iterm2api.ClientOriginatedMessage{
		Submessage: &iterm2api.ClientOriginatedMessage_ActivateRequest{
			ActivateRequest: &iterm2api.ActivateRequest{
				Identifier: &iterm2api.ActivateRequest_SessionId{SessionId: *ctr.SessionId},
				ActivateApp: &iterm2api.ActivateRequest_App{
					IgnoringOtherApps: bol(true),
				},
				OrderWindowFront: bol(true),
				SelectSession:    bol(true),
			},
		},
	})
	if err != nil {
		return fmt.Errorf("error sending activate to session %q: %w", *ctr.SessionId, err)
	}
	if status := resp.GetSendTextResponse().GetStatus(); status != iterm2api.SendTextResponse_OK {
		return fmt.Errorf("unexpected status for session %q: %s", *ctr.SessionId, status)
	}
	return nil
}
func waitForClose(client *iterm2client.Client) error {
	resp, err := client.Call(&iterm2api.ClientOriginatedMessage{
		Submessage: &iterm2api.ClientOriginatedMessage_NotificationRequest{
			NotificationRequest: &iterm2api.NotificationRequest{
				NotificationType: notificationType(iterm2api.NotificationType_NOTIFY_ON_TERMINATE_SESSION),
			},
		},
	})
	if err != nil {
		return fmt.Errorf("error subscribing %w", err)
	}
	if status := resp.GetSendTextResponse().GetStatus(); status != iterm2api.SendTextResponse_OK {
		return fmt.Errorf("unexpected status: %s", status)
	}
	return nil
}

func str(s string) *string {
	return &s
}
func notificationType(i iterm2api.NotificationType) *iterm2api.NotificationType {
	return &i
}

func bol(b bool) *bool {
	return &b
}
