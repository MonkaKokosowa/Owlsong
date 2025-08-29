package main

import (
	"log"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
)

// UserSpeaking contains the speaking state and a timer for a user.
type UserSpeaking struct {
	Speaking bool
	Timer    *time.Timer
}

var (
	// VoiceConnections is a map of guild IDs to voice connections.
	VoiceConnections = make(map[string]*discordgo.VoiceConnection)
	// SsrcUserMap is a map of SSRC to user IDs.
	SsrcUserMap = make(map[uint32]string)
	// UserSpeakingMap is a map of user IDs to their speaking state.
	UserSpeakingMap = make(map[string]*UserSpeaking)
	// Mutex to protect access to the maps.
	Mutex = &sync.Mutex{}
)

// StartBot initializes and starts the Discord bot.
func StartBot(token, guildID, channelID string) {
	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatal("error creating Discord session:", err)
	}

	dg.AddHandler(ready)
	dg.AddHandler(voiceStateUpdate)

	dg.Identify.Intents = discordgo.IntentsGuilds | discordgo.IntentsGuildVoiceStates

	err = dg.Open()
	if err != nil {
		log.Fatal("error opening connection:", err)
	}

	log.Println("Bot is now running.  Press CTRL-C to exit.")

	// Join the specified voice channel
	_, err = joinVoiceChannel(dg, guildID, channelID)
	if err != nil {
		log.Printf("error joining voice channel: %v", err)
	}
}

func ready(s *discordgo.Session, event *discordgo.Ready) {
	log.Println("Bot is ready!")
}

func voiceStateUpdate(s *discordgo.Session, v *discordgo.VoiceStateUpdate) {
	log.Printf("Voice state updated for user %s in channel %s", v.UserID, v.ChannelID)
}
func voiceSpeakingUpdate(vc *discordgo.VoiceConnection, vs *discordgo.VoiceSpeakingUpdate) {
	Mutex.Lock()
	defer Mutex.Unlock()
	SsrcUserMap[uint32(vs.SSRC)] = vs.UserID
}

func joinVoiceChannel(s *discordgo.Session, guildID, channelID string) (*discordgo.VoiceConnection, error) {
	vc, err := s.ChannelVoiceJoin(guildID, channelID, false, false)
	if err != nil {
		return nil, err
	}

	vc.AddHandler(voiceSpeakingUpdate)
	VoiceConnections[guildID] = vc

	// Start a goroutine to listen for Opus packets.
	go func() {
		for p := range vc.OpusRecv {
			Mutex.Lock()
			userID, ok := SsrcUserMap[p.SSRC]
			if !ok {
				Mutex.Unlock()
				continue
			}

			user, ok := UserSpeakingMap[userID]
			if !ok {
				log.Printf("User %s started speaking", userID)
				user = &UserSpeaking{Speaking: true}
				UserSpeakingMap[userID] = user
			}

			if user.Timer != nil {
				user.Timer.Stop()
			}
			user.Timer = time.AfterFunc(200*time.Millisecond, func() {
				Mutex.Lock()
				defer Mutex.Unlock()
				log.Printf("User %s stopped speaking", userID)
				delete(UserSpeakingMap, userID)
			})
			Mutex.Unlock()
		}
	}()

	return vc, nil
}
