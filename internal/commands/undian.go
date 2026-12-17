package commands

import (
	"fmt"
	"math/rand"
	"regexp"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

func HandleUndian(s *discordgo.Session, i *discordgo.InteractionCreate) {
	RespondDeferred(s, i)
	go LogMagangAction(s, i, "/undian (Publik)")

	pesertaStr := OptionStringValue(OptionByName(i.ApplicationCommandData().Options, "peserta"))
	re := regexp.MustCompile(`<@!?(\d+)>`)
	matches := re.FindAllStringSubmatch(pesertaStr, -1)

	if len(matches) < 2 {
		EditDeferredResponse(s, i, "❌ Minimal pesertanya 2 orang dong Chuy biar bisa diundi! (Pastikan pakai tag @nama)")
		return
	}

	winners := make([]string, 0, len(matches))
	for _, match := range matches {
		winners = append(winners, match[1])
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	r.Shuffle(len(winners), func(idx1, idx2 int) {
		winners[idx1], winners[idx2] = winners[idx2], winners[idx1]
	})

	embed := &discordgo.MessageEmbed{Title: "🎲 Mengocok Nama...", Color: 0xE67E22}
	var resultText strings.Builder

	for idx, winner := range winners {
		sisaPeserta := len(winners) - idx
		if sisaPeserta > 1 {
			visualOffset := r.Intn(sisaPeserta)
			totalKedip := r.Intn(6) + 2
			for kedip := 0; kedip < totalKedip; kedip++ {
				randomVisual := winners[idx+((visualOffset+kedip)%sisaPeserta)]
				embed.Description = "Jeng jeng! Inilah urutan hasil undiannya:\n\n" + resultText.String() + fmt.Sprintf("**%d.** <@%s> 🔄\n", idx+1, randomVisual)
				_, _ = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Embeds: &[]*discordgo.MessageEmbed{embed}})
				time.Sleep(500 * time.Millisecond)
			}
		}

		resultText.WriteString(fmt.Sprintf("**%d.** <@%s> ✅\n", idx+1, winner))
		embed.Description = "Jeng jeng! Inilah urutan hasil undiannya:\n\n" + resultText.String()
		if idx == len(winners)-1 {
			embed.Title = "🎉 Hasil Undian Selesai!"
			embed.Color = 0xF1C40F
		}
		_, _ = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Embeds: &[]*discordgo.MessageEmbed{embed}})
		if sisaPeserta > 1 {
			time.Sleep(800 * time.Millisecond)
		}
	}
}
