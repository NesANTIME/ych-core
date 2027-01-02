package function

import (
	"errors"
	"log/slog"
	"os"

	"ych-core/config/model"
	"ych-core/logger"
	"ych-core/util"

	"github.com/songgao/water"
	"github.com/vishvananda/netlink"
)

type IfTap struct {
	name   string
	config *water.Config
	device *water.Interface
}

func NewIfTap(name string, cfg *model.Configuration) *IfTap {
	name = cfg.User.PrefixIfTap + util.SanitizeLabName(name, cfg.User.PrefixIfTap)

	return &IfTap{
		name: name,
		config: &water.Config{
			DeviceType: water.TAP,
			PlatformSpecificParams: water.PlatformSpecificParams{
				Name:    name,
				Persist: false,
				Permissions: &water.DevicePermissions{
					Owner: uint(os.Geteuid()),
					Group: uint(os.Getegid()),
				},
			},
		},
	}
}

func (i *IfTap) GetName() string {
	return i.name
}

func (i *IfTap) Create() error {
	if i.device != nil {
		err := logger.CodeError("0x31453I")
		slog.Error(err, slog.String("interface", i.name))

		return errors.New(err)
	}

	device, err := water.New(*i.config)
	if err != nil {
		slog.Error(logger.CodeError("0x00071I"),
			slog.String("IfTap", i.name),
			slog.Any("error", err),
		)

		return err
	}

	i.device = device

	slog.Info(logger.CodeInfo("Ix0938"),
		slog.String("IfTap", i.name),
	)

	return nil
}

func (i *IfTap) Up() error {
	if i.device == nil {
		err := logger.CodeError("0x44912I")
		slog.Error(err, slog.String("interface", i.name))

		return errors.New(err)
	}

	link, err := netlink.LinkByName(i.name)
	if err != nil {
		slog.Error(logger.CodeError("0x00972I"),
			slog.String("IfTap", i.name),
			slog.Any("error", err),
		)

		return err
	}

	if err := netlink.LinkSetUp(link); err != nil {
		slog.Error(logger.CodeError("0x00032I"),
			slog.String("IfTap", i.name),
			slog.Any("error", err),
		)

		return err
	}

	slog.Info(logger.CodeInfo("Ix7311"),
		slog.String("IfTap", i.name),
	)

	return nil
}

func (i *IfTap) Close() error {
	if i.device == nil {
		return nil
	}

	err := i.device.Close()
	i.device = nil

	if err != nil {
		slog.Error(logger.CodeError("0x00077I"),
			slog.String("IfTap", i.name),
			slog.Any("error", err),
		)

		return err
	}

	slog.Info(logger.CodeInfo("Ix1368"),
		slog.String("IfTap", i.name),
	)

	return nil
}
