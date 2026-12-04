package cmd

import (
	"os"

	"github.com/henryppercy/hp-source/internal/site"
	"github.com/spf13/cobra"
)

func newSiteCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "site",
		Short: "Build and serve the static site",
	}
	cmd.AddCommand(
		newSiteBuildCmd(a),
		newSiteServeCmd(a),
		newSiteUploadCmd(a),
		newSiteBackupDBCmd(a),
	)
	return cmd
}

func newSiteBuildCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "build",
		Short: "Build the static site",
		RunE: func(cmd *cobra.Command, args []string) error {
			out, _ := cmd.Flags().GetString("out")
			from, _ := cmd.Flags().GetString("from")

			id, err := site.RecordBuild(a.repo, from)
			if err != nil {
				return err
			}
			if err := site.Build(a.repo, out, includeImages(cmd)); err != nil {
				return err
			}
			return a.repo.MarkBuildSuccess(id)
		},
	}
	cmd.Flags().String("out", "./dist", "Output directory for the built site")
	cmd.Flags().String("from", site.HomeSlug, "Location slug the build is filed from")
	cmd.Flags().Bool("images", false, "Copy local images into the output (default false, unless HP_IMAGE_PATTERN is unset)")
	return cmd
}

func includeImages(cmd *cobra.Command) bool {
	if cmd.Flags().Changed("images") {
		v, _ := cmd.Flags().GetBool("images")
		return v
	}
	return os.Getenv("HP_IMAGE_PATTERN") == ""
}

func newSiteServeCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Build and serve the static site locally",
		RunE: func(cmd *cobra.Command, args []string) error {
			out, _ := cmd.Flags().GetString("out")
			addr, _ := cmd.Flags().GetString("addr")
			watch, _ := cmd.Flags().GetBool("watch")
			drafts, _ := cmd.Flags().GetBool("drafts")
			return site.Serve(a.repo, out, site.ServeConfig{
				Addr:   addr,
				Watch:  watch,
				Drafts: drafts,
				DBPath: a.dbPath,
			})
		},
	}
	cmd.Flags().String("out", site.DevOutDir, "Output directory for the built site.")
	cmd.Flags().String("addr", ":8080", "Address to serve on")
	cmd.Flags().Bool("watch", false, "Rebuild on template/asset and database changes (reads from internal/site on disk)")
	cmd.Flags().Bool("drafts", false, "Include draft posts in the build, for previewing before publishing")
	return cmd
}

func newSiteUploadCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "upload",
		Short: "Sync local images to the R2 bucket",
		RunE: func(cmd *cobra.Command, args []string) error {
			return site.UploadImages()
		},
	}
}

func newSiteBackupDBCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "backup-db",
		Short: "Snapshot the database and upload it to the R2 backup bucket",
		RunE: func(cmd *cobra.Command, args []string) error {
			return site.BackupDatabase(a.db)
		},
	}
}
