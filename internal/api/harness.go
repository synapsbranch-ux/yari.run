package api

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	yariv1 "github.com/synapsbranch-ux/yari.run/gen/yari/v1"
	"github.com/synapsbranch-ux/yari.run/internal/agent/harness"
	"github.com/synapsbranch-ux/yari.run/internal/authz"
	"github.com/synapsbranch-ux/yari.run/internal/db"
	"github.com/synapsbranch-ux/yari.run/internal/db/dbsqlc"
)

const (
	maxHarnessArgs     = 32
	maxHarnessArgBytes = 1000
)

// imageRefRE accepts a container image reference: optional registry host (with port), path,
// optional tag, optional sha256 digest.
var imageRefRE = regexp.MustCompile(`^([a-z0-9]([a-z0-9.-]*[a-z0-9])?(:[0-9]{1,5})?/)?[a-z0-9]+([._-][a-z0-9]+)*(/[a-z0-9]+([._-][a-z0-9]+)*)*(:[A-Za-z0-9_][A-Za-z0-9_.-]{0,127})?(@sha256:[a-f0-9]{64})?$`)

var protocolToProto = map[harness.Protocol]yariv1.HarnessProtocol{
	harness.ProtocolOpenAI:    yariv1.HarnessProtocol_HARNESS_PROTOCOL_OPENAI,
	harness.ProtocolAnthropic: yariv1.HarnessProtocol_HARNESS_PROTOCOL_ANTHROPIC,
	harness.ProtocolGemini:    yariv1.HarnessProtocol_HARNESS_PROTOCOL_GEMINI,
}

func protocolFromProto(p yariv1.HarnessProtocol) (harness.Protocol, bool) {
	for k, v := range protocolToProto {
		if v == p {
			return k, true
		}
	}
	return "", false
}

func builtInToProto(h harness.Harness) *yariv1.Harness {
	return &yariv1.Harness{Id: h.ID, Name: h.Name, Description: h.Description, BuiltIn: true, Command: h.Command, Protocol: protocolToProto[h.Protocol], AcceptsPrompt: h.AcceptsPrompt()}
}

func harnessToProto(h dbsqlc.Harness) *yariv1.Harness {
	return &yariv1.Harness{
		Id: h.ID.String(), Name: h.Name, Image: h.Image, Command: h.Command, Protocol: protocolToProto[harness.Protocol(h.Protocol)],
		Description: "Runs " + h.Image, CreatedBy: h.CreatedBy.String(), CreatedAt: ts(h.CreatedAt), AcceptsPrompt: true,
	}
}

func orgScope(id uuid.UUID) authz.Scope { return authz.Scope{Type: authz.ScopeOrganization, ID: id} }

// ListHarnesses lists the built-in harnesses and the organization's own. Needs organization.read.
func (s *Server) ListHarnesses(ctx context.Context, req *connect.Request[yariv1.ListHarnessesRequest]) (*connect.Response[yariv1.ListHarnessesResponse], error) {
	org, err := parseID("organization_id", req.Msg.OrganizationId)
	if err != nil {
		return nil, err
	}
	resp := &yariv1.ListHarnessesResponse{DefaultHarness: harness.Default}
	for _, h := range harness.BuiltIns() {
		resp.Harnesses = append(resp.Harnesses, builtInToProto(h))
	}
	err = s.inOrg(ctx, org, func(ctx context.Context, t *tx) error {
		if _, err := t.check(ctx, authz.OrganizationRead, orgScope(org)); err != nil {
			return err
		}
		rows, err := t.Q.ListHarnesses(ctx)
		if err != nil {
			return err
		}
		for _, r := range rows {
			resp.Harnesses = append(resp.Harnesses, harnessToProto(r))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(resp), nil
}

// CreateHarness adds an organization harness. Needs agent.manage on the organization.
func (s *Server) CreateHarness(ctx context.Context, req *connect.Request[yariv1.CreateHarnessRequest]) (*connect.Response[yariv1.CreateHarnessResponse], error) {
	org, err := parseID("organization_id", req.Msg.OrganizationId)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Msg.Name)
	if name == "" || len([]rune(name)) > 60 {
		return nil, invalid("name must be 1 to 60 characters")
	}
	for _, b := range harness.BuiltIns() {
		if strings.EqualFold(b.Name, name) {
			return nil, invalid("%s is already built in", b.Name)
		}
	}
	image := strings.TrimSpace(req.Msg.Image)
	if len(image) > 300 || !imageRefRE.MatchString(image) {
		return nil, invalid("image must be a container image reference, for example registry.example.com/team/aider:0.86")
	}
	cmd := req.Msg.Command
	if len(cmd) == 0 || len(cmd) > maxHarnessArgs || strings.TrimSpace(cmd[0]) == "" {
		return nil, invalid("command must have 1 to %d arguments, starting with the program to run", maxHarnessArgs)
	}
	for _, a := range cmd {
		if len(a) > maxHarnessArgBytes || strings.ContainsRune(a, 0) {
			return nil, invalid("each command argument must be at most %d bytes", maxHarnessArgBytes)
		}
	}
	protocol, ok := protocolFromProto(req.Msg.Protocol)
	if !ok {
		return nil, invalid("protocol must be OpenAI, Anthropic or Gemini")
	}

	var out dbsqlc.Harness
	err = s.inOrg(ctx, org, func(ctx context.Context, t *tx) error {
		if _, err := t.check(ctx, authz.AgentManage, orgScope(org)); err != nil {
			return err
		}
		if out, err = t.Q.CreateHarness(ctx, dbsqlc.CreateHarnessParams{
			ID: db.NewID(), OrganizationID: org, Name: name, Image: image, Command: cmd, Protocol: string(protocol), CreatedBy: t.P.ID,
		}); err != nil {
			return err
		}
		return t.audit(ctx, "agent.harness.create", orgScope(org), out.ID.String(),
			map[string]any{"name": name, "image": image, "command": cmd, "protocol": string(protocol)}, uuid.Nil, uuid.Nil)
	})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&yariv1.CreateHarnessResponse{Harness: harnessToProto(out)}), nil
}

// DeleteHarness removes an organization harness. Past sessions keep its name. Needs agent.manage.
func (s *Server) DeleteHarness(ctx context.Context, req *connect.Request[yariv1.DeleteHarnessRequest]) (*connect.Response[yariv1.DeleteHarnessResponse], error) {
	id, err := parseID("harness_id", req.Msg.HarnessId)
	if err != nil {
		return nil, err
	}
	err = s.findOrg(ctx, "harness", func(ctx context.Context, t *tx) error {
		h, err := t.Q.GetHarness(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return errNotHere
		}
		if err != nil {
			return err
		}
		if _, err := t.check(ctx, authz.AgentManage, orgScope(t.Org)); err != nil {
			return err
		}
		if _, err := t.Q.DeleteHarness(ctx, id); err != nil {
			return fmt.Errorf("delete harness: %w", err)
		}
		return t.audit(ctx, "agent.harness.delete", orgScope(t.Org), id.String(), map[string]any{"name": h.Name}, uuid.Nil, uuid.Nil)
	})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&yariv1.DeleteHarnessResponse{}), nil
}
