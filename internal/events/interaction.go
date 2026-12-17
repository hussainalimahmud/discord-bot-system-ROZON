package events

import (
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"

	"rozon-go-bot/internal/commands"
)

func (h *Handler) OnChannelDelete(s *discordgo.Session, ch *discordgo.ChannelDelete) {
	if ch == nil || ch.Channel == nil {
		return
	}

	if err := h.CmdCtx.Tickets.Remove(ch.ID); err != nil {
		log.Printf("Gagal menghapus catatan aktivitas tiket %s: %v", ch.ID, err)
	}

	owner, tracked := h.CmdCtx.Guard.Owner(ch.GuildID)
	if !tracked || owner.ChannelID != ch.ID {
		return
	}

	h.CmdCtx.Guard.Remove(ch.GuildID)
	botState, err := s.State.VoiceState(ch.GuildID, s.State.User.ID)
	if err != nil || botState == nil || botState.ChannelID != ch.ID {
		return
	}

	if err := s.ChannelVoiceJoinManual(ch.GuildID, "", false, false); err != nil {
		log.Printf("Gagal keluar dari voice channel yang dihapus %s: %v", ch.ID, err)
		return
	}

	log.Printf("Satpam ROZON otomatis keluar karena voice channel %s dihapus.", ch.ID)
}

func (h *Handler) OnInteractionCreate(s *discordgo.Session, i *discordgo.InteractionCreate) {
	switch i.Type {
	case discordgo.InteractionApplicationCommand:
		commands.Dispatch(h.CmdCtx, s, i)
	case discordgo.InteractionMessageComponent:
		h.handleMessageComponent(s, i)
	case discordgo.InteractionModalSubmit:
		h.handleModalSubmit(s, i)
	}
}

func (h *Handler) handleMessageComponent(s *discordgo.Session, i *discordgo.InteractionCreate) {
	customID := i.MessageComponentData().CustomID
	switch {
	case customID == "tutup_tiket":
		commands.HandleCloseTicketButton(h.CmdCtx, s, i)
	case customID == "tiket_bantuan":
		commands.HandleCreateTicketButton(h.CmdCtx, s, i)
	case strings.HasPrefix(customID, "hapus_ch:"):
		token := strings.TrimPrefix(customID, "hapus_ch:")
		commands.HandleDeleteChannelConfirmButton(h.CmdCtx, s, i, token)
	case strings.HasPrefix(customID, "batal_hapus_ch:"):
		token := strings.TrimPrefix(customID, "batal_hapus_ch:")
		commands.HandleDeleteChannelCancelButton(h.CmdCtx, s, i, token)
	}
}

func (h *Handler) handleModalSubmit(s *discordgo.Session, i *discordgo.InteractionCreate) {
	customID := i.ModalSubmitData().CustomID
	if strings.HasPrefix(customID, "modal_hapus_ch:") {
		token := strings.TrimPrefix(customID, "modal_hapus_ch:")
		commands.HandleDeleteChannelModal(h.CmdCtx, s, i, token)
	}
}
