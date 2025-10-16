package main

import (
	"context"
	"fmt"
	"github.com/emiago/diago"
	"github.com/emiago/diago/media"
	"github.com/emiago/sipgo"
	"github.com/emiago/sipgo/sip"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"
)

func handler(inDialog *diago.DialogServerSession) {

	callId := inDialog.InviteRequest.CallID().String()
	src := inDialog.FromUser()
	dst := inDialog.ToUser()
	slog.Info("Incoming call", "id", callId, "src", src, "dst", dst)

	switch {
	case strings.HasSuffix(dst, "486"):
		handlerUserBusy(inDialog)
	case strings.HasSuffix(dst, "500"):
		handlerServerError(inDialog)
	case strings.HasSuffix(dst, "180200"):
		handlerRingingAnswer(inDialog)
	case strings.HasSuffix(dst, "183200"):
		handlerProgressAnswer(inDialog)
	default:
		handlerEcho(inDialog)
	}

	<-inDialog.Context().Done()
	slog.Info("Call ended", "reason", inDialog.Context().Err())

}

func handlerUserBusy(inDialog *diago.DialogServerSession) {
	err := inDialog.Respond(486, "Busy Here", nil)
	if err != nil {
		slog.Error("Failed to send busy", "error", err)
		return
	}
}

func handlerServerError(inDialog *diago.DialogServerSession) {
	reason := sip.NewHeader("Reason", "Q.850;cause=41,SIP;cause=500")
	err := inDialog.Respond(500, "Internal Server Error", nil, reason)
	if err != nil {
		slog.Error("Failed to send busy", "error", err)
		return
	}
}

func handlerEcho(inDialog *diago.DialogServerSession) {

	inDialog.OnState(func(s sip.DialogState) {
		slog.Info("Dialog state changed", "state", s)
	})

	err := inDialog.Answer()
	if err != nil {
		slog.Error("Failed to send answer", "error", err)
		return
	}

	ctx := inDialog.Context()
	select {
	case <-ctx.Done():
	case <-time.After(30 * time.Second):
		err = inDialog.Hangup(context.TODO())
		if err != nil {
			slog.Error("Failed to hangup", "error", err)
			return
		}
	}

}

func handlerProgressAnswer(inDialog *diago.DialogServerSession) {
	var pb diago.AudioPlaybackControl

	inDialog.OnState(func(s sip.DialogState) {
		slog.Info("Dialog state changed", "state", s)
		switch s {
		case sip.DialogStateEnded:
			if pb.BitDepth > 0 {
				pb.Stop()
			}
		}
	})

	err := inDialog.Trying()
	if err != nil {
		slog.Error("Failed to send trying", "error", err)
		return
	}

	err = inDialog.ProgressMedia()
	if err != nil {
		slog.Error("Failed to send progress", "error", err)
		return
	}

	pb, err = inDialog.PlaybackControlCreate()
	if err != nil {
		slog.Error("Failed to create playback", "error", err)
		return
	}

	_, err = pb.PlayFile("static/ringback.wav")
	if err != nil {
		slog.Error("Playing failed", "error", err)
	}

	if inDialog.Context().Err() != nil {
		return
	}

	err = inDialog.Answer()
	if err != nil {
		slog.Error("Failed to send answer", "error", err)
		return
	}

	_, err = pb.PlayFile("static/dialogo.wav")
	if err != nil {
		slog.Error("Failed to play file answer", "error", err)
		return
	}

	if inDialog.Context().Err() != nil {
		return
	}

	err = inDialog.Hangup(context.TODO())
	if err != nil {
		slog.Error("Failed to hangup", "error", err)
		return
	}

}

func handlerRingingAnswer(inDialog *diago.DialogServerSession) {

	var pb diago.AudioPlaybackControl

	inDialog.OnState(func(s sip.DialogState) {
		fmt.Println("Dialog state changed", "state", s)
		switch s {
		case sip.DialogStateEnded:
			if pb.BitDepth > 0 {
				pb.Stop()
			}
		}
	})

	err := inDialog.Trying()
	if err != nil {
		slog.Error("Failed to send trying", "error", err)
		return
	}

	err = inDialog.Ringing()
	if err != nil {
		slog.Error("Failed to send ringing", "error", err)
		return
	}

	ctx := inDialog.Context()
	select {
	case <-ctx.Done():
		return
	case <-time.After(5 * time.Second):
		// continue
	}

	err = inDialog.Answer()
	if err != nil {
		slog.Error("Failed to send answer", "error", err)
		return
	}

	pb, err = inDialog.PlaybackControlCreate()
	if err != nil {
		slog.Error("Failed to create playback", "error", err)
		return
	}

	_, err = pb.PlayFile("static/dialogo.wav")
	if err != nil {
		slog.Error("Playing failed", "error", err)
		return
	}

	if inDialog.Context().Err() != nil {
		return
	}

	err = inDialog.Hangup(context.TODO())
	if err != nil {
		slog.Error("Failed to hangup", "error", err)
		return
	}

}

func main() {

	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(os.Getenv("LOG_LEVEL"))); err != nil {
		lvl = slog.LevelInfo
	}
	slog.SetLogLoggerLevel(lvl)
	media.RTPDebug = os.Getenv("RTP_DEBUG") == "true"
	media.RTCPDebug = os.Getenv("RTCP_DEBUG") == "true"
	sip.SIPDebug = os.Getenv("SIP_DEBUG") == "true"
	sip.TransactionFSMDebug = os.Getenv("SIP_TRANSACTION_DEBUG") == "true"

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	transport := diago.Transport{
		Transport: "UDP",
		BindHost:  "0.0.0.0",
		BindPort:  5060,
	}

	media.RTPPortStart = 7000
	if n, _ := strconv.Atoi(os.Getenv("RTP_PORT_START")); n > 0 && n < 65536 {
		media.RTPPortStart = n
	}

	media.RTPPortEnd = 8000
	if n, _ := strconv.Atoi(os.Getenv("RTP_PORT_END")); n > 0 && n < 65536 {
		media.RTPPortEnd = n
	}

	if n, _ := strconv.Atoi(os.Getenv("BIND_PORT")); n > 0 && n < 65536 {
		transport.BindPort = n
	}

	if s := os.Getenv("EXTERNAL_HOST"); s != "" {
		transport.ExternalHost = s
	}

	ua, err := sipgo.NewUA()
	if err != nil {
		slog.Error("Failed to create UA", "error", err)
		return
	}
	dg := diago.NewDiago(ua, diago.WithTransport(transport))

	err = dg.Serve(ctx, handler)
	if err != nil {
		slog.Error("Failed to serve", "error", err)
		return
	}
}
