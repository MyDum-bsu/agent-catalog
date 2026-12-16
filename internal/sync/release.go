package sync

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json/v2"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/MyDum-bsu/agent-catalog/internal/index"
	"github.com/MyDum-bsu/agent-catalog/internal/lint"
	"github.com/MyDum-bsu/agent-catalog/internal/runtime"
	"github.com/MyDum-bsu/agent-catalog/internal/schema"
)

const releaseSigningDomain = "agent-catalog-release-v2\n"

var (
	gitOIDRe = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)
	sha256Re = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// ReleaseDescriptor is the Ed25519-signed out-of-tree release descriptor (agent-catalog-latest.json).
type ReleaseDescriptor struct {
	Schema         int    `json:"schema"`
	ReleaseSeq     uint64 `json:"release_seq"`
	Commit         string `json:"commit"`
	Tree           string `json:"tree"`
	BinarySHA256   string `json:"binary_sha256"`
	ManifestSHA256 string `json:"manifest_sha256"`
	PromotedAt     string `json:"promoted_at"`
	Sig            string `json:"sig"`
}

type unsignedDescriptor struct {
	Schema         int    `json:"schema"`
	ReleaseSeq     uint64 `json:"release_seq"`
	Commit         string `json:"commit"`
	Tree           string `json:"tree"`
	BinarySHA256   string `json:"binary_sha256"`
	ManifestSHA256 string `json:"manifest_sha256"`
	PromotedAt     string `json:"promoted_at"`
}

func (d ReleaseDescriptor) signingBytes() ([]byte, error) {
	u := unsignedDescriptor{
		Schema:         d.Schema,
		ReleaseSeq:     d.ReleaseSeq,
		Commit:         d.Commit,
		Tree:           d.Tree,
		BinarySHA256:   d.BinarySHA256,
		ManifestSHA256: d.ManifestSHA256,
		PromotedAt:     d.PromotedAt,
	}
	raw, err := json.Marshal(u, json.Deterministic(true))
	if err != nil {
		return nil, err
	}
	return append([]byte(releaseSigningDomain), raw...), nil
}

func (d ReleaseDescriptor) validateFields() error {
	if d.Schema != schema.Version {
		return fmt.Errorf("descriptor schema must be %d", schema.Version)
	}
	if d.ReleaseSeq == 0 {
		return errors.New("descriptor release_seq must be >= 1")
	}
	if !gitOIDRe.MatchString(d.Commit) || !gitOIDRe.MatchString(d.Tree) || len(d.Commit) != len(d.Tree) {
		return errors.New("descriptor requires valid commit and tree object IDs")
	}
	if !sha256Re.MatchString(d.BinarySHA256) || !sha256Re.MatchString(d.ManifestSHA256) {
		return errors.New("descriptor requires valid 64-hex binary_sha256 and manifest_sha256")
	}
	if _, err := time.Parse(time.RFC3339, d.PromotedAt); err != nil {
		return fmt.Errorf("descriptor promoted_at must be RFC3339: %w", err)
	}
	if strings.TrimSpace(d.Sig) == "" {
		return errors.New("descriptor sig is required")
	}
	return nil
}

// ParsePublicKey parses an Ed25519 public key from base64 (as in keys/release-pub.ed25519),
// hex, raw 32 bytes, or PKIX PEM.
func ParsePublicKey(data []byte) (ed25519.PublicKey, error) {
	if len(data) == ed25519.PublicKeySize {
		return ed25519.PublicKey(append([]byte(nil), data...)), nil
	}
	trimmed := strings.TrimSpace(string(data))
	if block, _ := pem.Decode([]byte(trimmed)); block != nil {
		pub, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("parse PEM public key: %w", err)
		}
		ek, ok := pub.(ed25519.PublicKey)
		if !ok {
			return nil, errors.New("PEM public key is not Ed25519")
		}
		return ek, nil
	}
	if dec, err := base64.StdEncoding.DecodeString(trimmed); err == nil && len(dec) == ed25519.PublicKeySize {
		return ed25519.PublicKey(dec), nil
	}
	if dec, err := base64.RawStdEncoding.DecodeString(trimmed); err == nil && len(dec) == ed25519.PublicKeySize {
		return ed25519.PublicKey(dec), nil
	}
	if dec, err := hex.DecodeString(trimmed); err == nil && len(dec) == ed25519.PublicKeySize {
		return ed25519.PublicKey(dec), nil
	}
	return nil, errors.New("unrecognized Ed25519 public key format")
}

// ParsePrivateKey parses an Ed25519 private key from raw 32-byte seed, raw 64-byte key,
// base64, hex, or PKCS8 PEM.
func ParsePrivateKey(data []byte) (ed25519.PrivateKey, error) {
	if len(data) == ed25519.SeedSize {
		return ed25519.NewKeyFromSeed(data), nil
	}
	if len(data) == ed25519.PrivateKeySize {
		return ed25519.PrivateKey(append([]byte(nil), data...)), nil
	}
	trimmed := strings.TrimSpace(string(data))
	if block, _ := pem.Decode([]byte(trimmed)); block != nil {
		key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("parse PEM private key: %w", err)
		}
		ek, ok := key.(ed25519.PrivateKey)
		if !ok {
			return nil, errors.New("PEM private key is not Ed25519")
		}
		return ek, nil
	}
	for _, decode := range []func(string) ([]byte, error){
		base64.StdEncoding.DecodeString,
		base64.RawStdEncoding.DecodeString,
		hex.DecodeString,
	} {
		if dec, err := decode(trimmed); err == nil {
			if len(dec) == ed25519.SeedSize {
				return ed25519.NewKeyFromSeed(dec), nil
			}
			if len(dec) == ed25519.PrivateKeySize {
				return ed25519.PrivateKey(dec), nil
			}
		}
	}
	return nil, errors.New("unrecognized Ed25519 private key format")
}

// SignDescriptor signs a ReleaseDescriptor with an Ed25519 private key.
func SignDescriptor(d ReleaseDescriptor, priv ed25519.PrivateKey) (ReleaseDescriptor, error) {
	d.Schema = schema.Version
	if d.PromotedAt == "" {
		d.PromotedAt = time.Now().UTC().Format(time.RFC3339)
	}
	msg, err := d.signingBytes()
	if err != nil {
		return ReleaseDescriptor{}, err
	}
	sig := ed25519.Sign(priv, msg)
	d.Sig = base64.StdEncoding.EncodeToString(sig)
	if err := d.validateFields(); err != nil {
		return ReleaseDescriptor{}, err
	}
	pub := priv.Public().(ed25519.PublicKey)
	if !ed25519.Verify(pub, msg, sig) {
		return ReleaseDescriptor{}, errors.New("self-verification of Ed25519 signature failed")
	}
	return d, nil
}

// VerifyDescriptorBytes decodes and verifies a signed ReleaseDescriptor against pub.
func VerifyDescriptorBytes(data []byte, pub ed25519.PublicKey) (ReleaseDescriptor, error) {
	var d ReleaseDescriptor
	if err := schema.Decode(data, &d); err != nil {
		return ReleaseDescriptor{}, fmt.Errorf("decode release descriptor: %w", err)
	}
	if err := d.validateFields(); err != nil {
		return ReleaseDescriptor{}, err
	}
	sig, err := base64.StdEncoding.DecodeString(d.Sig)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return ReleaseDescriptor{}, errors.New("malformed Ed25519 signature")
	}
	msg, err := d.signingBytes()
	if err != nil {
		return ReleaseDescriptor{}, err
	}
	if !ed25519.Verify(pub, msg, sig) {
		return ReleaseDescriptor{}, errors.New("invalid Ed25519 release signature")
	}
	return d, nil
}

// LoadAndVerifyDescriptor reads and verifies an out-of-tree descriptor file against a trusted public key file.
func LoadAndVerifyDescriptor(descPath, pubkeyPath string) (ReleaseDescriptor, error) {
	pubBytes, _, err := runtime.ReadRegularLimit(pubkeyPath, 16<<10)
	if err != nil {
		return ReleaseDescriptor{}, fmt.Errorf("read trusted pubkey %s: %w", pubkeyPath, err)
	}
	pub, err := ParsePublicKey(pubBytes)
	if err != nil {
		return ReleaseDescriptor{}, err
	}
	descBytes, _, err := runtime.ReadRegularLimit(descPath, 64<<10)
	if err != nil {
		return ReleaseDescriptor{}, fmt.Errorf("read release descriptor %s: %w", descPath, err)
	}
	return VerifyDescriptorBytes(descBytes, pub)
}

// PromoteOptions configures catalog release promote.
type PromoteOptions struct {
	CatalogRoot    string
	BinaryPath     string
	KeyFile        string
	PubkeyFile     string
	DescriptorPath string
	StageDir       string // optional immutable release staging dir (<data>/releases/<commit>)
	Commit         string
	Tree           string
	ReleaseSeq     uint64 // optional explicit sequence; defaults to prev+1
	LintOptions    lint.Options
}

// PromoteResult summarizes a promoted signed release.
type PromoteResult struct {
	Descriptor     ReleaseDescriptor `json:"descriptor"`
	DescriptorPath string            `json:"descriptor_path"`
	StagedDir      string            `json:"staged_dir,omitempty"`
}

// PromoteRelease validates a clean catalog snapshot and binary, increments release_seq
// monotonically, signs the out-of-tree release descriptor with an 0600 Ed25519 private key,
// optionally stages the immutable release directory, and atomically writes the descriptor.
func PromoteRelease(opts PromoteOptions) (PromoteResult, error) {
	if opts.CatalogRoot == "" || opts.BinaryPath == "" || opts.KeyFile == "" || opts.DescriptorPath == "" {
		return PromoteResult{}, errors.New("release promote requires --root, --binary, --key-file, and --descriptor")
	}
	// 1. Validate private key file is regular non-symlink with strict 0600 permissions.
	keyBytes, keyInfo, err := runtime.ReadRegularLimit(opts.KeyFile, 16<<10)
	if err != nil {
		return PromoteResult{}, fmt.Errorf("read private key: %w", err)
	}
	if keyInfo.Mode().Perm()&0077 != 0 {
		return PromoteResult{}, fmt.Errorf("private key %s must have 0600 permissions (got %04o)", opts.KeyFile, keyInfo.Mode().Perm())
	}
	priv, err := ParsePrivateKey(keyBytes)
	if err != nil {
		return PromoteResult{}, err
	}
	derivedPub := priv.Public().(ed25519.PublicKey)

	// Cross-check public key if specified or present in catalog root.
	pubPath := opts.PubkeyFile
	if pubPath == "" {
		cand := filepath.Join(opts.CatalogRoot, "keys", "release-pub.ed25519")
		if _, err := os.Lstat(cand); err == nil {
			pubPath = cand
		}
	}
	if pubPath != "" {
		pubBytes, _, err := runtime.ReadRegularLimit(pubPath, 16<<10)
		if err != nil {
			return PromoteResult{}, fmt.Errorf("read public key %s: %w", pubPath, err)
		}
		pub, err := ParsePublicKey(pubBytes)
		if err != nil {
			return PromoteResult{}, err
		}
		if !pub.Equal(derivedPub) {
			return PromoteResult{}, errors.New("private key does not match trusted release public key")
		}
	}

	// 2. Snapshot and lint catalog release cleanly.
	dir, err := schema.OpenDir(opts.CatalogRoot)
	if err != nil {
		return PromoteResult{}, err
	}
	defer dir.Close()
	tree, err := schema.Snapshot(dir)
	if err != nil {
		return PromoteResult{}, err
	}
	rep := lint.Check(tree, opts.LintOptions)
	if err := rep.Err(); err != nil {
		return PromoteResult{}, fmt.Errorf("release lint failed: %w", err)
	}
	manifestSHA, err := index.Revision(rep.Records)
	if err != nil {
		return PromoteResult{}, err
	}

	// 3. Determine and cross-check Git commit and tree OIDs.
	commit := opts.Commit
	treeOID := opts.Tree
	if _, err := os.Lstat(filepath.Join(opts.CatalogRoot, ".git")); err == nil {
		dirty, err := runGit(opts.CatalogRoot, "status", "--porcelain")
		if err != nil {
			return PromoteResult{}, err
		}
		if dirty != "" {
			return PromoteResult{}, errors.New("refusing to promote dirty Git checkout")
		}
		headCommit, err := runGit(opts.CatalogRoot, "rev-parse", "--verify", "HEAD^{commit}")
		if err != nil {
			return PromoteResult{}, err
		}
		headTree, err := runGit(opts.CatalogRoot, "rev-parse", "--verify", "HEAD^{tree}")
		if err != nil {
			return PromoteResult{}, err
		}
		if commit != "" && commit != headCommit {
			return PromoteResult{}, fmt.Errorf("commit mismatch: --commit %s != HEAD %s", commit, headCommit)
		}
		if treeOID != "" && treeOID != headTree {
			return PromoteResult{}, fmt.Errorf("tree mismatch: --tree %s != HEAD^{tree} %s", treeOID, headTree)
		}
		commit = headCommit
		treeOID = headTree
	} else {
		if treeOID == "" {
			treeOID = runtime.GitTreeOID(tree, len(commit) == 64)
		}
		if commit == "" {
			return PromoteResult{}, errors.New("non-git release requires explicit --commit")
		}
	}

	// 4. Verify binary is an executable regular file and hash it.
	binSHA, binInfo, err := runtime.FileSHA256(opts.BinaryPath)
	if err != nil {
		return PromoteResult{}, fmt.Errorf("hash release binary: %w", err)
	}
	if binInfo.Mode().Perm()&0111 == 0 {
		return PromoteResult{}, fmt.Errorf("release binary %s is not executable", opts.BinaryPath)
	}

	// 5. Enforce monotonic release_seq relative to existing descriptor.
	var prevSeq uint64
	if existing, _, err := runtime.ReadRegularLimit(opts.DescriptorPath, 64<<10); err == nil {
		var prev ReleaseDescriptor
		if decErr := schema.Decode(existing, &prev); decErr != nil {
			return PromoteResult{}, fmt.Errorf("existing descriptor %s is corrupt: %w", opts.DescriptorPath, decErr)
		}
		prevSeq = prev.ReleaseSeq
	} else if !errors.Is(err, os.ErrNotExist) {
		return PromoteResult{}, err
	}
	seq := opts.ReleaseSeq
	if seq == 0 {
		seq = prevSeq + 1
	} else if seq <= prevSeq {
		return PromoteResult{}, fmt.Errorf("release_seq %d must be strictly greater than previous %d", seq, prevSeq)
	}

	// 6. Optionally stage immutable release snapshot (<stageDir>/<commit> + bin/catalog).
	var stagedDir string
	if opts.StageDir != "" {
		stagedDir = filepath.Join(opts.StageDir, commit)
		if err := stageReleaseSnapshot(opts.CatalogRoot, opts.BinaryPath, binSHA, stagedDir); err != nil {
			return PromoteResult{}, err
		}
	}

	// 7. Sign and atomically write descriptor (0600).
	desc, err := SignDescriptor(ReleaseDescriptor{
		Schema:         schema.Version,
		ReleaseSeq:     seq,
		Commit:         commit,
		Tree:           treeOID,
		BinarySHA256:   binSHA,
		ManifestSHA256: manifestSHA,
		PromotedAt:     time.Now().UTC().Format(time.RFC3339),
	}, priv)
	if err != nil {
		return PromoteResult{}, err
	}
	raw, err := json.Marshal(desc, json.Deterministic(true))
	if err != nil {
		return PromoteResult{}, err
	}
	if err := runtime.WriteFileAtomic(opts.DescriptorPath, append(raw, '\n'), 0600); err != nil {
		return PromoteResult{}, err
	}
	return PromoteResult{
		Descriptor:     desc,
		DescriptorPath: opts.DescriptorPath,
		StagedDir:      stagedDir,
	}, nil
}

func stageReleaseSnapshot(catalogRoot, binPath, wantBinSHA, dstDir string) error {
	parent := filepath.Dir(dstDir)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	// If already staged with matching binary digest and active dir, verify and keep.
	if info, err := os.Lstat(dstDir); err == nil && info.IsDir() {
		gotSHA, _, err := runtime.FileSHA256(filepath.Join(dstDir, "bin", "catalog"))
		if err == nil && gotSHA == wantBinSHA {
			return nil
		}
	}
	tmpDir, err := os.MkdirTemp(parent, ".stage-"+filepath.Base(dstDir)+"-*")
	if err != nil {
		return err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(tmpDir)
		}
	}()
	// Copy validated catalog content excluding .git.
	root, err := schema.OpenDir(catalogRoot)
	if err != nil {
		return err
	}
	tree, err := schema.Snapshot(root)
	root.Close()
	if err != nil {
		return err
	}
	for _, name := range tree.Names() {
		f := tree[name]
		target := filepath.Join(tmpDir, filepath.FromSlash(name))
		if f.Mode.IsDir() {
			if err := os.MkdirAll(target, 0755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(target, f.Data, f.Mode.Perm()); err != nil {
			return err
		}
	}
	// Copy binary into bin/catalog and verify digest.
	binData, _, err := runtime.ReadRegularLimit(binPath, 256<<20)
	if err != nil {
		return err
	}
	stageBin := filepath.Join(tmpDir, "bin", "catalog")
	if err := os.MkdirAll(filepath.Dir(stageBin), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(stageBin, binData, 0755); err != nil {
		return err
	}
	gotSHA, _, err := runtime.FileSHA256(stageBin)
	if err != nil || gotSHA != wantBinSHA {
		return errors.New("staged release binary sha256 mismatch")
	}
	if err := os.Rename(tmpDir, dstDir); err != nil {
		// If another concurrent promoter raced us, check if dstDir is already valid.
		if got, _, gerr := runtime.FileSHA256(filepath.Join(dstDir, "bin", "catalog")); gerr == nil && got == wantBinSHA {
			return nil
		}
		return err
	}
	cleanup = false
	return nil
}

func runGit(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = []string{
		"PATH=/usr/bin:/bin",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL=" + os.DevNull,
	}
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}
