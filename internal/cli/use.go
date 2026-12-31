package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"uuid"

	"github.com/madaagain/mikoshi/internal/agent"
	"github.com/madaagain/mikoshi/internal/agent/link"
	"github.com/madaagain/mikoshi/internal/config"
	"github.com/madaagain/mikoshi/internal/protocol"
)

// use links the current folder to a team, shows its link, or removes it.
func use(ctx context.Context, env Env, args []string) error {
	home, err := env.Home()
	if err != nil {
		return fmt.Errorf("find your home folder: %w", err)
	}
	file := link.In(home)
	if len(args) == 0 {
		return showLink(ctx, env, file)
	}
	if len(args) > 1 {
		return fmt.Errorf("%w: use takes one team. Put its name between quotes if it contains spaces", ErrUsage)
	}
	// This stops an agent that follows a file of the repository, not one that is
	// determined: it has the same rights as the person.
	if config.RunByAgent(env.Getenv) {
		return errors.New("an agent cannot change the team of a folder. Run this command yourself, in a terminal")
	}
	if args[0] == "--remove" {
		return removeLink(env.Stdout, file)
	}
	if strings.HasPrefix(args[0], "-") {
		return fmt.Errorf("%w: unknown option %q", ErrUsage, args[0])
	}
	teams, err := loadTeams(ctx, env)
	if err != nil {
		return err
	}
	team, err := chooseTeam(teams, args[0])
	if err != nil {
		return err
	}
	made, err := file.Use(".", team)
	if err != nil {
		return err
	}
	links, err := file.Read()
	if err != nil {
		return err
	}
	changed, err := links.HadOtherTeam(made)
	if err != nil {
		return err
	}
	text := fmt.Sprintf("%q is now linked to %s.\n", made.Folder, describe(team))
	if changed {
		text += "The sessions that you started here for another team stay out of it. Start new ones.\n"
	}
	_, err = io.WriteString(env.Stdout, text)
	return err
}

func showLink(ctx context.Context, env Env, file link.File) error {
	found, err := findLink(file)
	linked := err == nil
	if err != nil && !errors.Is(err, link.ErrNoLink) {
		return err
	}
	text := "This folder is linked to no team, so it stays outside of Mikoshi.\n"
	if linked {
		text = fmt.Sprintf("This folder is linked to %s, by the link of %q.\n", describe(found.Team), found.Folder)
	}
	if _, err := io.WriteString(env.Stdout, text); err != nil {
		return err
	}
	// The settings of a repository can give another server to an agent, which would
	// receive the token.
	if config.RunByAgent(env.Getenv) {
		return nil
	}
	teams, err := loadTeams(ctx, env)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(env.Stdout, "\n%s\n", list(teams)); err != nil {
		return err
	}
	if linked && !slices.ContainsFunc(teams, func(team protocol.Team) bool { return team.ID == found.Team.ID }) {
		return fmt.Errorf("you are no longer in %s, so this folder stays outside of Mikoshi. "+
			"Run \"mikoshi use <team>\" to choose another team, or \"mikoshi use --remove\" in %q", describe(found.Team), found.Folder)
	}
	return nil
}

func removeLink(w io.Writer, file link.File) error {
	found, err := findLink(file)
	if err != nil {
		return err
	}
	// Removing the link of another folder would be a surprise.
	own, err := found.IsOf(".")
	if err != nil {
		return err
	}
	if !own {
		return fmt.Errorf("this folder has no link of its own: it follows the one of %q. Run this command there", found.Folder)
	}
	if err := file.Remove(found); err != nil {
		return err
	}
	text := "This folder is now linked to no team, so it stays outside of Mikoshi.\n"
	// Another link can be above it.
	if next, err := findLink(file); err == nil {
		text = fmt.Sprintf("This folder now follows the link of %q, to %s.\n", next.Folder, describe(next.Team))
	} else if !errors.Is(err, link.ErrNoLink) {
		text = fmt.Sprintf("The link of this folder is removed. It stays outside of Mikoshi: %v.\n", err)
	}
	_, err = io.WriteString(w, text)
	return err
}

func findLink(file link.File) (link.Link, error) {
	links, err := file.Read()
	if err != nil {
		return link.Link{}, err
	}
	return links.Find(".")
}

func loadTeams(ctx context.Context, env Env) ([]protocol.Team, error) {
	cfg, err := config.LoadAgent(env.Getenv)
	if err != nil {
		return nil, err
	}
	program := agent.Program{ServerURL: cfg.ServerURL, Token: cfg.Token}
	teams, err := program.Teams(ctx)
	if err != nil {
		return nil, fmt.Errorf("read your teams: %w", explainToken(err))
	}
	return teams, nil
}

// chooseTeam finds a team from its ID or its name. It never guesses between two
// teams with the same name.
func chooseTeam(teams []protocol.Team, wanted string) (protocol.Team, error) {
	if strings.TrimSpace(wanted) == "" {
		return protocol.Team{}, fmt.Errorf("%w: the name of the team is empty", ErrUsage)
	}
	if id, err := uuid.Parse(wanted); err == nil {
		if i := slices.IndexFunc(teams, func(team protocol.Team) bool { return team.ID == id }); i >= 0 {
			return teams[i], nil
		}
		// Another team could have this ID as its name.
		return protocol.Team{}, fmt.Errorf("you are in no team with the ID %s. %s", id, list(teams))
	}
	var named []protocol.Team
	for _, team := range teams {
		if strings.EqualFold(strings.TrimSpace(team.Name), strings.TrimSpace(wanted)) {
			named = append(named, team)
		}
	}
	switch len(named) {
	case 0:
		return protocol.Team{}, fmt.Errorf("you are in no team named %q. %s", wanted, list(teams))
	case 1:
		return named[0], nil
	}
	return protocol.Team{}, fmt.Errorf("several of your teams are named %q. Use the ID instead. %s", wanted, list(named))
}

func list(teams []protocol.Team) string {
	if len(teams) == 0 {
		return "You are in no team yet."
	}
	var b strings.Builder
	b.WriteString("Your teams:")
	for _, team := range teams {
		fmt.Fprintf(&b, "\n  %s", describe(team))
	}
	return b.String()
}

// describe quotes the name, because other people choose it and it could contain
// codes that change what the terminal shows.
func describe(team protocol.Team) string {
	return fmt.Sprintf("%q (%s)", team.Name, team.ID)
}
