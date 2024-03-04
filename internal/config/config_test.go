package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFormatDSN(t *testing.T) {

	err := os.Setenv("CONFIG_PATH", "../../config/local.yaml")
	if err != nil {
		t.Errorf("Can't set CONFIG_PATH")
	}

	cfg := MustLoad()
	t.Logf("config.MustLoad completed \n")
	t.Logf("%s\n", cfg)

	// Act
	require.Equal(t, cfg.PgSqlParams.FormatDSN(), "user=postgres password=postgres dbname=mydb sslmode=disable")
	require.NotEqual(t, cfg.PgSqlParams.FormatDSN(), "user=sqlite password=sqlite dbname=mysql sslmode=disable")

}

func TestMustLoad(t *testing.T) {

	err := os.Setenv("CONFIG_PATH", "../../config/local.yaml")
	if err != nil {
		t.Errorf("Can't set CONFIG_PATH")
	}

	cfg := MustLoad()
	t.Logf("config.MustLoad completed \n")
	t.Logf("%s\n", cfg)

	// Assert
	require.Equal(t, cfg.Address, "localhost:8088")
	require.Equal(t, cfg.PgSqlParams.FormatDSN(), "user=postgres password=postgres dbname=mydb sslmode=disable")
	require.NotEqual(t, cfg.PgSqlParams.FormatDSN(), "user=sqlite password=sqlite dbname=mysql sslmode=disable")

}
