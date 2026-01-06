package global

import "github.com/spf13/viper"

func InitConfig() {
	viper.SetConfigFile("../srv-shipping_order/config/config.yaml")
	err := viper.ReadInConfig()
	if err != nil {
		return
	}
	err = viper.Unmarshal(&Conf)
	if err != nil {
		return
	}
}
