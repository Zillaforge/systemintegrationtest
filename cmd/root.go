package cmd

import (
	"fmt"
	"os"
	"path"
	"systemintegrationtest/cmd/args"
	"systemintegrationtest/cmd/list"
	"systemintegrationtest/cmd/make"
	"systemintegrationtest/cmd/sit"
	cnt "systemintegrationtest/constants"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"pegasus-cloud.com/aes/toolkits/errors"
)

var (
	rootCmd = &cobra.Command{
		Use:   cnt.Kind,
		Short: cnt.UpperAbbrName,
		Long:  cnt.Name,
	}
	globalConfig = path.Join(cnt.GlobalConfigPath, cnt.GlobalConfigFilename)
)

// Execute root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.AddCommand(sit.NewSITCmd(), list.NewListCmd(), make.NewMakeCmd())
	rootCmd.PersistentFlags().StringVarP(&args.CfgFileG, "config", "c", globalConfig, "config file")
}

func initConfig() {
	viper.SetConfigType("yaml")
	if args.CfgFileG != "" {
		viper.SetConfigFile(args.CfgFileG)
	}

	if err := viper.MergeInConfig(); err != nil {
		err = errors.New(cnt.ReadConfigFailedErr).WithInner(err)
		fmt.Println(err.Error())
		os.Exit(1)
	}
}
