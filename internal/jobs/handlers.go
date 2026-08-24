package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"hwj-gowork-109/internal/audit"
	"hwj-gowork-109/internal/clock"
	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/sqlite"
)

// RetryProbeHandler 失败重试探针：payload {"fail_times": n} 表示前 n 次尝试失败。
// 用于验证失败作业的持久化重试与重启恢复。
func RetryProbeHandler(ctx context.Context, d *Deps, job *domain.Job) error {
	var payload struct {
		FailTimes int `json:"fail_times"`
	}
	_ = json.Unmarshal([]byte(job.PayloadJSON), &payload)
	if job.Attempts <= payload.FailTimes {
		return fmt.Errorf("探针按配置失败: 第 %d 次尝试", job.Attempts)
	}
	return nil
}

// ScanWindowExpiring 天窗临期扫描：进行中窗口在 horizon 毫秒内结束则告警一次。
func ScanWindowExpiring(horizonMs int64) Scanner {
	return func(ctx context.Context, d *Deps) error {
		now := clock.Millis(d.Clock)
		wins, err := d.DB.Repos().ExpiringWindows(ctx, now, now+horizonMs)
		if err != nil {
			return err
		}
		for _, w := range wins {
			if err := notifyOnce(ctx, d, domain.JobTypeWindowExpiring, domain.EntityWindow, w.ID,
				fmt.Sprintf("天窗窗口 %d 将于 %d 结束，请确认开通进度", w.ID, w.EndAt), now); err != nil {
				return err
			}
		}
		return nil
	}
}

// ScanBlockadeTimeout 封锁超时扫描：超过解除期限的封锁置超时标记、写审计并告警。
// 对同一封锁的重复扫描保持幂等：若在并发扫描或重启恢复等情形下该封锁已被置超时标记，
// MarkBlockadeTimeout 返回 ErrVersionConflict，此处视为已处理并跳过，
// 不再递增版本、不再写审计、不再重复告警。
func ScanBlockadeTimeout(ctx context.Context, d *Deps) error {
	now := clock.Millis(d.Clock)
	items, err := d.DB.Repos().OverdueBlockades(ctx, now)
	if err != nil {
		return err
	}
	for _, b := range items {
		err := d.DB.WithinTx(ctx, func(tx *sqlite.Repos) error {
			if err := tx.MarkBlockadeTimeout(ctx, b.ID, now); err != nil {
				// 已被置超时标记：保持幂等，事务回滚后跳过后续副作用。
				return err
			}
			if err := audit.Record(ctx, tx, domain.EntityBlockade, b.ID, "timeout", "system", b, nil, now); err != nil {
				return err
			}
			return tx.AddNotification(ctx, &domain.Notification{
				JobType: domain.JobTypeBlockadeTimeout, RefEntity: domain.EntityBlockade, RefID: b.ID,
				Message:   fmt.Sprintf("封锁命令 %s 已超过解除期限 %d", b.CommandNo, b.LiftDeadlineAt),
				CreatedAt: now,
			})
		})
		if err != nil {
			// 版本冲突意味着封锁已被（并发地）置超时，属预期幂等结果，跳过该封锁。
			if errors.Is(err, sqlite.ErrVersionConflict) {
				continue
			}
			return err
		}
	}
	return nil
}

// ScanDefectEscalation 缺陷升级扫描：超过时限的未关闭缺陷提升等级并顺延时限。
func ScanDefectEscalation(escalateHours int) Scanner {
	return func(ctx context.Context, d *Deps) error {
		now := clock.Millis(d.Clock)
		items, err := d.DB.Repos().OverdueDefects(ctx, now)
		if err != nil {
			return err
		}
		for _, def := range items {
			nextDue := now + int64(escalateHours)*3600*1000
			newLevel := domain.EscalateLevel(def.Level)
			err := d.DB.WithinTx(ctx, func(tx *sqlite.Repos) error {
				if err := tx.EscalateDefect(ctx, def.ID, newLevel, nextDue, now); err != nil {
					return err
				}
				if err := audit.Record(ctx, tx, domain.EntityDefect, def.ID, "escalate", "system", def, nil, now); err != nil {
					return err
				}
				return tx.AddNotification(ctx, &domain.Notification{
					JobType: domain.JobTypeDefectEscalation, RefEntity: domain.EntityDefect, RefID: def.ID,
					Message:   fmt.Sprintf("缺陷 %d 超时未关闭，等级升级为 %s", def.ID, newLevel),
					CreatedAt: now,
				})
			})
			if err != nil {
				return err
			}
		}
		return nil
	}
}

// ScanPermitExpiry 许可到期扫描：过期许可置为 expired 并告警。
func ScanPermitExpiry(ctx context.Context, d *Deps) error {
	now := clock.Millis(d.Clock)
	items, err := d.DB.Repos().ExpiredPermits(ctx, now)
	if err != nil {
		return err
	}
	for _, p := range items {
		err := d.DB.WithinTx(ctx, func(tx *sqlite.Repos) error {
			if err := tx.ExpirePermit(ctx, p.ID, now); err != nil {
				return err
			}
			if err := audit.Record(ctx, tx, domain.EntityPermit, p.ID, "expire", "system", p, nil, now); err != nil {
				return err
			}
			return tx.AddNotification(ctx, &domain.Notification{
				JobType: domain.JobTypePermitExpiry, RefEntity: domain.EntityPermit, RefID: p.ID,
				Message:   fmt.Sprintf("开通许可 %d 已到期", p.ID),
				CreatedAt: now,
			})
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// ScanGroundingExpiring 接地临期扫描：已确认接地临近失效则告警一次。
func ScanGroundingExpiring(warnMinutes int64) Scanner {
	return func(ctx context.Context, d *Deps) error {
		now := clock.Millis(d.Clock)
		items, err := d.DB.Repos().ExpiringGroundings(ctx, now, now+warnMinutes*60*1000)
		if err != nil {
			return err
		}
		for _, g := range items {
			if err := notifyOnce(ctx, d, "grounding_expiring", domain.EntityGrounding, g.ID,
				fmt.Sprintf("接地措施 %d 将于 %d 失效", g.ID, g.ValidUntil), now); err != nil {
				return err
			}
		}
		return nil
	}
}

// notifyOnce 告警去重：同一作业类型与对象仅告警一次。
func notifyOnce(ctx context.Context, d *Deps, jobType, refEntity string, refID int64, message string, now int64) error {
	exists, err := d.DB.Repos().NotificationExists(ctx, jobType, refEntity, refID)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	return d.DB.Repos().AddNotification(ctx, &domain.Notification{
		JobType: jobType, RefEntity: refEntity, RefID: refID, Message: message, CreatedAt: now,
	})
}
