package commands

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"rozon-go-bot/internal/config"
	"rozon-go-bot/internal/models"
)

func parseJailDuration(input string) (int64, bool, error) {
	trimmed := strings.ToLower(strings.TrimSpace(input))
	if trimmed == "" || trimmed == "infinite" || trimmed == "permanen" {
		return 0, true, nil
	}

	var numStr string
	var multiplier int64
	switch {
	case strings.HasSuffix(trimmed, "hari"):
		numStr = strings.TrimSpace(strings.TrimSuffix(trimmed, "hari"))
		multiplier = 86400
	case strings.HasSuffix(trimmed, "d"):
		numStr = strings.TrimSpace(strings.TrimSuffix(trimmed, "d"))
		multiplier = 86400
	case strings.HasSuffix(trimmed, "jam"):
		numStr = strings.TrimSpace(strings.TrimSuffix(trimmed, "jam"))
		multiplier = 3600
	case strings.HasSuffix(trimmed, "h"):
		numStr = strings.TrimSpace(strings.TrimSuffix(trimmed, "h"))
		multiplier = 3600
	case strings.HasSuffix(trimmed, "menit"):
		numStr = strings.TrimSpace(strings.TrimSuffix(trimmed, "menit"))
		multiplier = 60
	case strings.HasSuffix(trimmed, "m"):
		numStr = strings.TrimSpace(strings.TrimSuffix(trimmed, "m"))
	default:
		numStr = trimmed
		multiplier = 86400
	}
	if multiplier == 0 {
		multiplier = 60
	}

	num, err := strconv.ParseInt(numStr, 10, 64)
	if err != nil || num <= 0 {
		return 0, false, fmt.Errorf("durasi tidak valid")
	}
	maxInt64 := int64(^uint64(0) >> 1)
	if num > maxInt64/multiplier {
		return 0, false, fmt.Errorf("durasi terlalu besar")
	}
	return num * multiplier, false, nil
}

func HandlePenjara(ctx *Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	if !RequireAdminOrAccess(s, i) {
		return
	}
	if i.GuildID == "" {
		RespondEphemeral(s, i, "❌ Perintah ini hanya bisa digunakan di server.")
		return
	}

	options := i.ApplicationCommandData().Options
	aksi := OptionStringValue(OptionByName(options, "aksi"))
	if aksi == "" {
		aksi = "penjara"
	}

	memberOptionNames := []string{"member_1", "member_2", "member_3", "member_4", "member_5", "member_6", "member_7", "member_8", "member_9", "member_10"}

	switch aksi {
	case "daftar":
		prisoners, err := ctx.PrisonerRepo.ListAll()
		if err != nil {
			RespondEphemeral(s, i, fmt.Sprintf("❌ Gagal membaca daftar tahanan: %v", err))
			return
		}

		embed := &discordgo.MessageEmbed{Title: "⛓️ Daftar Tahanan Server", Color: 0x34495E}
		if len(prisoners) == 0 {
			embed.Description = "Saat ini tidak ada member yang sedang dipenjara. Server aman dan damai! 🕊️"
		} else {
			var sb strings.Builder
			sb.WriteString(fmt.Sprintf("Total Tahanan Aktif: **%d** orang\n\n", len(prisoners)))
			for idx, p := range prisoners {
				releaseStr := "♾️ **Permanen (Infinite)**"
				if p.ReleaseAt != nil {
					releaseStr = fmt.Sprintf("<t:%d:f> (<t:%d:R>)", *p.ReleaseAt, *p.ReleaseAt)
				}
				sb.WriteString(fmt.Sprintf(
					"**%d.** <@%s>\n• Dipenjara oleh: <@%s>\n• Waktu masuk: <t:%d:f> (<t:%d:R>)\n• Bebas pada: %s\n\n",
					idx+1, p.UserID, p.JailedBy, p.JailedAt, p.JailedAt, releaseStr,
				))
			}
			embed.Description = sb.String()
		}
		RespondWithEmbed(s, i, embed, true)

	case "penjara":
		targetIDs := CollectOptionIDs(options, memberOptionNames)
		if len(targetIDs) == 0 {
			RespondEphemeral(s, i, "❌ Pilih minimal satu member yang ingin dipenjara.")
			return
		}

		durasiRaw := OptionStringValue(OptionByName(options, "durasi"))
		secs, isInfinite, err := parseJailDuration(durasiRaw)
		if err != nil {
			EditDeferredResponse(s, i, "❌ Durasi tidak valid. Gunakan contoh `1hari`, `2jam`, `30menit`, `infinite`, atau `permanen`.")
			return
		}
		now := time.Now().Unix()
		var releaseAt *int64
		if !isInfinite && secs > 0 {
			if secs > int64(^uint64(0)>>1)-now {
				EditDeferredResponse(s, i, "❌ Durasi terlalu besar. Masukkan durasi yang lebih pendek.")
				return
			}
			ts := now + secs
			releaseAt = &ts
		}

		RespondDeferredEphemeral(s, i)

		callerIsAdminBesar := IsAdminBesarMember(i.Member)
		var success, skippedExisting, rejected []string

		for _, uid := range targetIDs {
			if s.State != nil && s.State.User != nil && uid == s.State.User.ID {
				rejected = append(rejected, fmt.Sprintf("<@%s> (Bot tidak bisa dipenjara)", uid))
				continue
			}

			if exists, err := ctx.PrisonerRepo.Exists(uid); err == nil && exists {
				skippedExisting = append(skippedExisting, fmt.Sprintf("<@%s>", uid))
				continue
			}

			targetMember, err := s.GuildMember(i.GuildID, uid)
			if err != nil {
				rejected = append(rejected, fmt.Sprintf("<@%s> (Member tidak ditemukan di server)", uid))
				continue
			}
			if IsBotTarget(targetMember) {
				rejected = append(rejected, fmt.Sprintf("<@%s> (Target adalah Bot / memiliki role Bot Member)", uid))
				continue
			}
			if IsAdminBesarMember(targetMember) {
				rejected = append(rejected, fmt.Sprintf("<@%s> (Target adalah Admin Besar (kebal penjara))", uid))
				continue
			}
			if !callerIsAdminBesar && HasAdminAccessMember(targetMember) {
				rejected = append(rejected, fmt.Sprintf("<@%s> (Admin Magang tidak boleh memenjarakan sesama Staff)", uid))
				continue
			}

			var saved []string
			for _, r := range targetMember.Roles {
				if r != config.CriminalRoleID {
					saved = append(saved, r)
				}
			}

			p := models.Prisoner{
				UserID:     uid,
				SavedRoles: strings.Join(saved, ","),
				JailedBy:   i.Member.User.ID,
				JailedAt:   now,
				ReleaseAt:  releaseAt,
			}

			if err := ctx.PrisonerRepo.Insert(p); err != nil {
				rejected = append(rejected, fmt.Sprintf("<@%s> (Gagal menyimpan ke database: %v)", uid, err))
				continue
			}

			jailRoles := []string{config.CriminalRoleID}
			if _, err := s.GuildMemberEdit(i.GuildID, uid, &discordgo.GuildMemberParams{Roles: &jailRoles}); err != nil {
				_ = ctx.PrisonerRepo.Delete(uid)
				rejected = append(rejected, fmt.Sprintf("<@%s> (Gagal mengubah role di Discord: %v)", uid, err))
				continue
			}

			if ctx.AntiSpam != nil {
				ctx.AntiSpam.RecordJailChange(true)
			}
			success = append(success, fmt.Sprintf("<@%s>", uid))
		}

		if !callerIsAdminBesar && len(success) > 0 {
			go LogMagangAction(s, i, fmt.Sprintf("/penjara (%s)", strings.Join(success, ", ")))
		}

		var sb strings.Builder
		if len(success) > 0 {
			durStr := "secara **Permanen (Infinite)**"
			if releaseAt != nil {
				durStr = fmt.Sprintf("sampai <t:%d:f> (<t:%d:R>)", *releaseAt, *releaseAt)
			}
			sb.WriteString(fmt.Sprintf("⚖️ **Berhasil memenjarakan:** %s %s!\n", strings.Join(success, ", "), durStr))
		}
		if len(skippedExisting) > 0 {
			sb.WriteString(fmt.Sprintf("⚠️ **Dilewati (Sudah berstatus tahanan):** %s\n", strings.Join(skippedExisting, ", ")))
		}
		if len(rejected) > 0 {
			sb.WriteString(fmt.Sprintf("❌ **Ditolak:** %s\n", strings.Join(rejected, ", ")))
		}
		EditDeferredResponse(s, i, sb.String())

	case "bebaskan":
		targetIDs := CollectOptionIDs(options, memberOptionNames)
		if len(targetIDs) == 0 {
			RespondEphemeral(s, i, "❌ Pilih minimal satu member yang ingin dibebaskan.")
			return
		}

		RespondDeferredEphemeral(s, i)

		var freed, notFound, failed []string
		for _, uid := range targetIDs {
			p, err := ctx.PrisonerRepo.Get(uid)
			if err != nil || p == nil {
				notFound = append(notFound, fmt.Sprintf("<@%s>", uid))
				continue
			}

			roles := p.SavedRoleIDs()
			isPermVIP := false
			if ctx.VIPRepo != nil {
				isPermVIP, _ = ctx.VIPRepo.Exists(uid)
			}
			vipAdded, vipRemoved, err := ctx.Roles.RestorePrisonerRoles(s, i.GuildID, uid, roles, isPermVIP)
			if err != nil {
				log.Printf("Gagal mengembalikan role %s saat bebaskan: %v", uid, err)
				failed = append(failed, fmt.Sprintf("<@%s> (role gagal dipulihkan)", uid))
				continue
			}
			if ctx.AntiSpam != nil {
				if vipAdded {
					ctx.AntiSpam.RecordVIPChange(true)
				} else if vipRemoved {
					ctx.AntiSpam.RecordVIPChange(false)
				}
			}
			if err := ctx.PrisonerRepo.Delete(uid); err != nil {
				log.Printf("Gagal menghapus data tahanan %s setelah role dipulihkan: %v", uid, err)
				failed = append(failed, fmt.Sprintf("<@%s> (role dipulihkan, data tahanan gagal dihapus)", uid))
				continue
			}
			if ctx.AntiSpam != nil {
				ctx.AntiSpam.RecordJailChange(false)
			}
			freed = append(freed, fmt.Sprintf("<@%s>", uid))
		}

		if !IsAdminBesarMember(i.Member) && len(freed) > 0 {
			go LogMagangAction(s, i, fmt.Sprintf("/penjara bebaskan (%s)", strings.Join(freed, ", ")))
		}

		var sb strings.Builder
		if len(freed) > 0 {
			sb.WriteString(fmt.Sprintf("🕊️ **Berhasil membebaskan dan mengembalikan role asli:** %s!\n", strings.Join(freed, ", ")))
		}
		if len(notFound) > 0 {
			sb.WriteString(fmt.Sprintf("❌ **Bukan tahanan (Tidak ditemukan di database penjara):** %s\n", strings.Join(notFound, ", ")))
		}
		if len(failed) > 0 {
			sb.WriteString(fmt.Sprintf("⚠️ **Belum selesai; data tahanan dipertahankan agar bisa dicoba lagi:** %s\n", strings.Join(failed, ", ")))
		}
		EditDeferredResponse(s, i, sb.String())
	}
}
