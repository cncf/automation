package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/go-github/v71/github"
	"github.com/oracle/oci-go-sdk/v65/core"
	"github.com/spf13/cobra"
)

var replacements = make(map[string]string)
var selectedRelease *github.RepositoryRelease

// Inserted into the PowerShell module scripts; $$ because it goes through regexp.ReplaceAllString
const psRetryHelper = `
function Invoke-WithRetry {
    param([scriptblock] $$ScriptBlock, [int] $$Attempts = 5, [int] $$DelaySeconds = 30)
    for ($$i = 1; $$i -le $$Attempts; $$i++) {
        try {
            & $$ScriptBlock
            return
        } catch {
            if ($$i -eq $$Attempts) { throw }
            Write-Host "Attempt $$i of $$Attempts failed: $$_"
            Start-Sleep -Seconds ($$DelaySeconds * $$i)
        }
    }
}
`

var Cmd = &cobra.Command{
	Use:  "gha-runner-vm",
	Long: "Generate and upload a new GHA runner image to OCI (Oracle Cloud Infrastructure)",
	RunE: run,
}
var args struct {
	debug         bool
	os            string
	osVersion     string
	arch          string
	bucketName    string
	compartmentId string
	namespace     string
	isoURL        string
	isoChecksum   string
}

func main() {
	log.SetFlags(log.Flags() | log.Lshortfile)

	if err := Cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	os.Exit(0)
}

func run(cmd *cobra.Command, argv []string) error {
	// 20250714: They changed it to images/ubuntu/templates/build.ubuntu-24_04.pkr.hcl
	filepath := "images/ubuntu/templates/"
	sourceFile := fmt.Sprintf("%sbuild.%s-%s.pkr.hcl", filepath, args.os, strings.ReplaceAll(args.osVersion, ".", "_"))
	varsFile := "variable.ubuntu.pkr.hcl"
	imageFile := "build/image.raw"
	filename := ""
	varsFilename := ""
	imageName := fmt.Sprintf("%s-%s-%s-gha-image", args.os, args.osVersion, args.arch)

	githubClient := github.NewClient(nil)
	releases, _, err := githubClient.Repositories.ListReleases(context.Background(), "actions", "runner-images", &github.ListOptions{PerPage: 100})
	if err != nil {
		log.Fatalf("Failed to list releases: %s\n", err)
	}
	for _, release := range releases {
		if *release.Prerelease {
			continue
		}
		releaseName := strings.ToLower(release.GetName())
		if !strings.Contains(releaseName, strings.ToLower(fmt.Sprintf("%s %s", args.os, args.osVersion))) {
			continue
		}
		// Filter by architecture: arm64 releases contain "arm64" in the name, amd64 ones don't
		if args.arch == "arm64" && !strings.Contains(releaseName, "arm64") {
			continue
		}
		if args.arch != "arm64" && strings.Contains(releaseName, "arm64") {
			continue
		}
		log.Printf("Found %s %s release: %s\n", args.os, args.osVersion, release.GetTagName())
		downloadURL := release.GetTarballURL()

		if exists, _ := imageExists(imageName, release.GetTagName()); exists {
			if os.Getenv("GITHUB_PERIODIC") == "true" {
				log.Println("Image already exists.")
				return nil
			}
		}

		log.Printf("Download URL: %s\n", downloadURL)

		filename, err = extractPackerFileFromURL(downloadURL, sourceFile)
		if err != nil {
			log.Fatalf("Failed to extract packer file: %s\n", err)
		}
		varsFilename, err = extractPackerFileFromURL(downloadURL, varsFile)
		if err != nil {
			log.Fatalf("Failed to extract packer file: %s\n", err)
		}
		selectedRelease = release
		break
	}

	pkrContent, err := os.ReadFile(filename)
	if err != nil {
		log.Fatalf("Failed to open file: %s\n", err)
	}

	// Read vars file
	varsContent, err := os.ReadFile(varsFilename)
	if err != nil {
		log.Fatalf("Failed to open vars file: %s\n", err)
	}

	for key, value := range replacements {
		log.Printf("Replacing %s with %s\n", key, value)
		pkrContent = bytes.ReplaceAll(pkrContent, []byte(key), []byte(value))
	}

	mergedContent := append(varsContent, []byte("\n")...)
	mergedContent = append(mergedContent, pkrContent...)

	newFile := fmt.Sprintf("%s-replaced.pkr.hcl", filename)

	out, err := os.Create(newFile)
	if err != nil {
		log.Fatalf("Failed to create file: %s\n", err)
	}
	defer out.Close()
	_, err = out.Write(mergedContent)
	if err != nil {
		log.Fatalf("Failed to write file: %s\n", err)
	}
	log.Printf("Replaced file written to: %s\n", out.Name())

	// Clean up the downloaded tarball
	err = os.Remove("images-release.tar.gz")
	if err != nil {
		log.Fatalf("Failed to remove tarball: %s\n", err)
	}

	baseDir := strings.Split(filename, "/")[0]
	installRunnerPackage(baseDir)

	//  move Azure mirror to lowest prio
	updatePackerConfig(baseDir, "/images/ubuntu/scripts/build/configure-apt-sources.sh", `(azure\.archive\.ubuntu\.com/ubuntu/\\t)priority:1`, `${1}priority:3`)
	updatePackerConfig(baseDir, "/images/ubuntu/scripts/build/configure-apt-sources.sh", `(https://archive\.ubuntu\.com/ubuntu/\\t)priority:2`, `${1}priority:1`)
	updatePackerConfig(baseDir, "/images/ubuntu/scripts/build/configure-apt-sources.sh", `(security\.ubuntu\.com/ubuntu/\\t)priority:3`, `${1}priority:2`)
	updatePackerConfig(baseDir, "/images/ubuntu/scripts/docs-gen/Generate-SoftwareReport.ps1", ".*Get-GHCupVersion.*", "")
	updatePackerConfig(baseDir, "/images/ubuntu/scripts/docs-gen/Generate-SoftwareReport.ps1", ".*Get-FastlaneVersion.*", "")
	updatePackerConfig(baseDir, "/images/ubuntu/scripts/build/install-pypy.sh", "bz2", "gz")
	updatePackerConfig(baseDir, "/images/ubuntu/scripts/build/install-google-chrome.sh", "invoke_tests \"Browsers\" \"Chromium\"", "apt-get install -y libxtst6\ninvoke_tests \"Browsers\" \"Chromium\"")
	// Upstream sed only rewrites the Azure mirror; cloud-init off-Azure writes archive.ubuntu.com or *.clouds.archive.ubuntu.com, leaving Apt.Tests.ps1's mirror-list check failing
	updatePackerConfig(baseDir, "/images/ubuntu/scripts/build/configure-apt-sources.sh", `http://azure\\\.archive\\\.ubuntu\\\.com/ubuntu/`, `http://[a-z0-9.-]*archive\.ubuntu\.com/ubuntu/*`)
	// pipx 1.17.11 needs packaging>=26.3 but resolute's Debian-owned packaging 26.0 can't be replaced by pip;
	// mirrors upstream main (actions/runner-images#14839) until a 26.04 release tarball carries the pin
	updatePackerConfig(baseDir, "/images/ubuntu/scripts/build/install-python.sh", `(?m)python3 -m pip install pipx$`, `python3 -m pip install "pipx==1.17.10"`)
	// Kotlin 2.5.0 ships kotlin-compiler-graalvm-native-image-windows-*.zip, which also matches upstream's URL filter;
	// mirrors upstream main (actions/runner-images#15451) until a release tarball carries the fix
	updatePackerConfig(baseDir, "/images/ubuntu/scripts/build/install-kotlin.sh", `contains\(\\"kotlin-compiler\\"\) and endswith\(\\"\.zip\\"\)`, `test(\"/kotlin-compiler-[0-9][0-9.]*zip$$\")`)
	// PSGallery via PowerShellGet v2 (PackageManagement/NuGet provider) fails intermittently with
	// "Source Location ... is not valid"; switch every download to PSResourceGet, which ships with pwsh 7.4+
	psModules := "/images/ubuntu/scripts/build/Install-PowerShellModules.ps1"
	psAzModules := "/images/ubuntu/scripts/build/Install-PowerShellAzModules.ps1"
	updatePackerConfig(baseDir, psModules, `(?m)^(# Specifies the installation policy|Set-PSRepository |# Try to update PowerShellGet|Install-Module -Name PowerShellGet|Update-Module -Name PowerShellGet).*\n`, "")
	updatePackerConfig(baseDir, psModules, `Install-Module -Name \$moduleName -RequiredVersion \$version -Scope AllUsers -SkipPublisherCheck -Force`, `Install-PSResource -Name $$moduleName -Version $$version -Scope AllUsers -TrustRepository -AcceptLicense -Quiet`)
	updatePackerConfig(baseDir, psModules, `Install-Module -Name \$moduleName -Scope AllUsers -SkipPublisherCheck -Force`, `Install-PSResource -Name $$moduleName -Scope AllUsers -TrustRepository -AcceptLicense -Quiet`)
	// Save-Module created $modulePath implicitly; Save-PSResource requires it to exist
	updatePackerConfig(baseDir, psAzModules, `(?m)^(\s*)Save-Module -Path \$modulePath -Name \$moduleName -RequiredVersion \$version -Force`, "${1}New-Item -ItemType Directory -Path $$modulePath -Force | Out-Null\n${1}Save-PSResource -Path $$modulePath -Name $$moduleName -Version $$version -TrustRepository -AcceptLicense -Quiet")
	// cdn.powershellgallery.com intermittently 404s existing packages from the build network; retry whole installs
	for _, script := range []string{psModules, psAzModules} {
		updatePackerConfig(baseDir, script, `(?m)^(Import-Module "\$env:HELPER_SCRIPTS/\.\./tests/Helpers\.psm1")$`, "${1}\n"+psRetryHelper)
		updatePackerConfig(baseDir, script, `(?m)^(\s*)((Install|Save)-PSResource .*)$`, `${1}Invoke-WithRetry { ${2} }`)
	}

	command := exec.Command("packer", "build", "-var", "architecture="+args.arch, newFile)

	command.Stdout = os.Stdout
	if err := command.Run(); err != nil {
		log.Print(command.String())
		log.Fatal("could not run command: ", err)
	}
	log.Printf("Packer build completed successfully.\n")

	timestamp := strconv.FormatInt(time.Now().UTC().UnixNano(), 10)

	objectName := fmt.Sprintf("ubuntu-gha-image-%s", timestamp)
	command = exec.Command("oci", "os", "object", "put", "--parallel-upload-count", "100", "--bucket-name", args.bucketName, "--name", objectName, "--file", imageFile)
	// expose object name to GitHub action
	f1, _ := os.OpenFile("/tmp/object_name", os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0600)
	defer f1.Close()
	fmt.Fprintln(f1, objectName)

	command.Stdout = os.Stdout
	if err := command.Run(); err != nil {
		log.Print(command.String())
		log.Fatal("could not run command: ", err)
	}

	// Import image name starting with rc- (release-candidate) -- github action will update it if tests are successful.
	command = exec.Command("oci", "compute", "image", "import", "from-object", "--bucket-name", args.bucketName, "--compartment-id", args.compartmentId, "--namespace", args.namespace, "--operating-system", "rc-"+imageName, "--display-name", "rc-"+imageName, "--name", objectName, "--operating-system-version", *selectedRelease.TagName, "--launch-mode", "PARAVIRTUALIZED")
	output, err := command.Output()
	if err != nil {
		log.Fatal("failed to run OCI command: ", err)
	}

	var result struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}

	if err := json.Unmarshal(output, &result); err != nil {
		log.Fatal("failed to parse JSON: ", err)
	}
	imageID := result.Data.ID

	// expose Image Id to GitHub action
	f2, _ := os.OpenFile("/tmp/image_ocid", os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0600)
	defer f2.Close()
	fmt.Fprintln(f2, imageID)

	// expose OS Image Tag to GitHub action
	f3, _ := os.OpenFile("/tmp/image_tag", os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0600)
	defer f3.Close()
	fmt.Fprintln(f3, *selectedRelease.TagName)

	for {
		state, err := getImageState(imageID)
		if err != nil {
			log.Println("Error checking image state:", err)
		} else {
			log.Println("Current lifecycle-state:", state)
			if state == "AVAILABLE" {
				log.Printf("Image %s is AVAILABLE!", imageID)
				break
			}
		}
		log.Println("Waiting for 60 seconds before retrying...")
		time.Sleep(60 * time.Second)
	}

	ociConfigFile := os.Getenv("OCI_CONFIG_FILE")
	if ociConfigFile == "" {
		ociConfigFile = os.Getenv("HOME") + "/.oci/config"
	}

	// Need to update arm64 image capabilities
	if args.arch == "arm64" {
		// Add VM.Standard.A1.Flex, VM.Standard.A2.Flex, VM.Standard.A4.Flex
		addListArm := []string{
			"BM.Standard.A1.160",
			"BM.Standard.A4.48",
			"VM.Standard.A1.Flex",
			"VM.Standard.A2.Flex",
			"VM.Standard.A4.Flex",
		}
		for _, machine := range addListArm {
			command = exec.Command("oci", "raw-request", "--config-file", ociConfigFile, "--http-method", "PUT", "--target-uri", "https://iaas.us-sanjose-1.oraclecloud.com/20160918/images/"+imageID+"/shapes/"+machine, "--request-body", "{\"ocpuConstraints\":{\"min\":\"1\",\"max\":\"80\"},\"memoryConstraints\":{\"minInGBs\":\"1\",\"maxInGBs\":\"512\"},\"imageId\":\""+imageID+"\",\"shape\":\""+machine+"\"}")
			output, err = command.CombinedOutput()
			if err != nil {
				log.Print(command.String())
				log.Printf("OCI command failed. Output:\n%s", string(output))
				log.Fatal("could not run command: ", err)
				exec.Command("oci", "compute", "image", "delete", "--force", "--image-id", imageID)
				return nil
			}
			log.Printf("%s compatibility added", machine)
		}

		// Remove other amd64/x86 compatibility
		removeList := []string{
			"BM.Standard2.52",
			"BM.DenseIO.E4.128",
			"BM.Standard.E4.128",
			"BM.Standard.E3.128",
			"BM.Standard.E2.64",
			"BM.DenseIO2.52",
			"VM.Standard.E6.Flex",
			"VM.Standard.E5.Flex",
			"VM.Standard.E4.Flex",
			"VM.Standard.E3.Flex",
			"VM.Standard2.1",
			"VM.Standard2.2",
			"VM.Standard2.4",
			"VM.Standard2.8",
			"VM.Standard2.16",
			"VM.Standard2.24",
			"VM.Standard.E2.1",
			"VM.Standard.E2.2",
			"VM.Standard.E2.4",
			"VM.Standard.E2.8",
			"VM.Standard.E2.1.Micro",
			"VM.Standard3.Flex",
			"VM.DenseIO2.8",
			"VM.DenseIO2.16",
			"VM.DenseIO2.24",
		}

		for _, machine := range removeList {
			command = exec.Command("oci", "raw-request", "--config-file", ociConfigFile, "--http-method", "DELETE", "--target-uri", "https://iaas.us-sanjose-1.oraclecloud.com/20160918/images/"+imageID+"/shapes/"+machine, "--request-body", "{\"imageId\":\""+imageID+"\"}")
			output, err := command.CombinedOutput()
			if err != nil {
				log.Print(command.String())
				log.Printf("OCI command failed. Output:\n%s", string(output))
				log.Fatal("could not run command: ", err)
				exec.Command("oci", "compute", "image", "delete", "--force", "--image-id", imageID)
				return nil
			}
			log.Printf("%s compatibility removed", machine)
			time.Sleep(time.Second)
		}

		// Update image capabilities
		// I'm so sorry, the capability-update.json is embedded to the command here, I tried all sort of things before this. To make a change, you can run:
		// cat capability-update.json | jq -c | jq -R '@json' | sed 's|\\\\\\|\\|g'
		command = exec.Command("oci", "raw-request", "--config-file", ociConfigFile, "--http-method", "POST", "--target-uri", "https://iaas.us-sanjose-1.oraclecloud.com/20160918/computeImageCapabilitySchemas", "--request-body", "{\"schemaData\":{\"Compute.Firmware\":{\"values\":[\"BIOS\",\"UEFI_64\"],\"defaultValue\":\"UEFI_64\",\"source\":\"IMAGE\",\"descriptorType\":\"enumstring\"},\"Compute.LaunchMode\":{\"values\":[\"NATIVE\",\"PARAVIRTUALIZED\"],\"defaultValue\":\"PARAVIRTUALIZED\",\"source\":\"IMAGE\",\"descriptorType\":\"enumstring\"},\"Compute.AMD_SecureEncryptedVirtualization\":{\"defaultValue\":\"false\",\"source\":\"IMAGE\",\"descriptorType\":\"boolean\"},\"Compute.SecureBoot\":{\"defaultValue\":\"false\",\"source\":\"IMAGE\",\"descriptorType\":\"boolean\"},\"Network.AttachmentType\":{\"values\":[\"NATIVE\",\"PARAVIRTUALIZED\"],\"defaultValue\":\"PARAVIRTUALIZED\",\"source\":\"IMAGE\",\"descriptorType\":\"enumstring\"},\"Network.IPv6Only\":{\"defaultValue\":\"false\",\"source\":\"IMAGE\",\"descriptorType\":\"boolean\"},\"Storage.BootVolumeType\":{\"values\":[\"ISCSI\",\"PARAVIRTUALIZED\"],\"defaultValue\":\"PARAVIRTUALIZED\",\"source\":\"IMAGE\",\"descriptorType\":\"enumstring\"},\"Storage.LocalDataVolumeType\":{\"values\":[\"ISCSI\",\"PARAVIRTUALIZED\"],\"defaultValue\":\"PARAVIRTUALIZED\",\"source\":\"IMAGE\",\"descriptorType\":\"enumstring\"},\"Storage.RemoteDataVolumeType\":{\"values\":[\"ISCSI\",\"PARAVIRTUALIZED\"],\"defaultValue\":\"PARAVIRTUALIZED\",\"source\":\"IMAGE\",\"descriptorType\":\"enumstring\"},\"Storage.ConsistentVolumeNaming\":{\"defaultValue\":\"true\",\"source\":\"IMAGE\",\"descriptorType\":\"boolean\"},\"Storage.Iscsi.MultipathDeviceSupported\":{\"defaultValue\":\"false\",\"source\":\"IMAGE\",\"descriptorType\":\"boolean\"},\"Storage.ParaVirtualization.EncryptionInTransit\":{\"defaultValue\":\"true\",\"source\":\"IMAGE\",\"descriptorType\":\"boolean\"},\"Storage.ParaVirtualization.AttachmentVersion\":{\"values\":[\"1\",\"2\"],\"defaultValue\":\"2\",\"source\":\"IMAGE\",\"descriptorType\":\"enuminteger\"}},\"imageId\":\""+imageID+"\",\"compartmentId\":\""+args.compartmentId+"\",\"computeGlobalImageCapabilitySchemaVersionName\":\"a3c588d1-282b-4937-9928-2570b5133968\"}")
		output, err = command.CombinedOutput()
		if err != nil {
			log.Print(command.String())
			log.Printf("OCI command failed. Output:\n%s", string(output))
			log.Fatal("could not run command: ", err)
			exec.Command("oci", "compute", "image", "delete", "--force", "--image-id", imageID)
			return nil
		}
		log.Printf("Image capabilities updated:\n%s", string(output))
	} else {
		// Add VM.GPU.A10.1 and VM.GPU.A10.2
		addList := []string{
			"VM.GPU.A10.1",
			"VM.GPU.A10.2",
		}
		for _, machine := range addList {
			command = exec.Command("oci", "raw-request", "--config-file", ociConfigFile, "--http-method", "PUT", "--target-uri", "https://iaas.us-sanjose-1.oraclecloud.com/20160918/images/"+imageID+"/shapes/"+machine, "--request-body", "{\"imageId\":\""+imageID+"\",\"shape\":\""+machine+"\"}")
			output, err = command.CombinedOutput()
			if err != nil {
				log.Print(command.String())
				log.Printf("OCI command failed. Output:\n%s", string(output))
				log.Fatal("could not run command: ", err)
				exec.Command("oci", "compute", "image", "delete", "--force", "--image-id", imageID)
				return nil
			}
			log.Printf("%s compatibility added", machine)
		}
	}

	log.Println("New Ubuntu 24.04 image created successfully.")
	return nil
}

func getImageState(imageID string) (string, error) {
	command := exec.Command("oci", "compute", "image", "get", "--image-id", imageID)

	output, err := command.Output()
	if err != nil {
		log.Printf("OCI command failed. Output:\n%s", string(output))
		return "", fmt.Errorf("failed to run OCI command: %w", err)
	}

	var result struct {
		Data struct {
			LifecycleState string `json:"lifecycle-state"`
		} `json:"data"`
	}

	if err := json.Unmarshal(output, &result); err != nil {
		return "", fmt.Errorf("failed to parse JSON: %w", err)
	}

	return result.Data.LifecycleState, nil
}

func imageExists(imageName, imageVersion string) (bool, error) {
	command := exec.Command("oci", "compute", "image", "list", "--compartment-id", args.compartmentId, "--operating-system", imageName, "--operating-system-version", imageVersion)
	output, err := command.CombinedOutput()

	if err != nil {
		log.Print(command.String())
		log.Printf("OCI command failed. Output:\n%s", string(output))
		log.Fatal("could not run command: ", err)
		return false, err
	}

	var response struct {
		Data []core.Image `json:"data"`
	}

	if len(output) == 0 {
		return false, fmt.Errorf("could not find image")
	}

	if err := json.Unmarshal(output, &response); err != nil {
		log.Printf("Error unmarshalling OCI response: %v. Response was: %s", err, string(output))
		return false, fmt.Errorf("could not unmarshal OCI response: %w", err)
	}

	for _, image := range response.Data {
		if image.OperatingSystem != nil && *image.OperatingSystem == imageName && image.OperatingSystemVersion != nil && *image.OperatingSystemVersion == imageVersion {
			log.Printf("Found image: %s", *image.OperatingSystemVersion)
			return true, nil
		}
	}

	return true, nil
}

func updatePackerConfig(baseDir string, filename string, searchString string, replaceString string) (string, error) {
	scriptName := baseDir + filename
	err := replaceInFileRegex(scriptName, map[*regexp.Regexp]string{
		regexp.MustCompile(searchString): replaceString,
	})
	if err != nil {
		log.Fatalf("Failed to patch %s: %v", filename, err)
		return "", err
	}
	return "", nil
}

func extractPackerFileFromURL(url string, path string) (string, error) {
	// Extract the packer file from the URL
	tarball := "images-release.tar.gz"

	out, err := os.Create(tarball)
	if err != nil {
		return "", err
	}
	defer out.Close()

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", err
	}
	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return "", err
	}

	return extractPackerFileFromTarball(tarball, path)
}

func extractPackerFileFromTarball(tarballPath string, path string) (string, error) {
	f, err := os.Open(tarballPath)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer f.Close()

	gzf, err := gzip.NewReader(f)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer gzf.Close()

	// Create a new tar reader
	tarReader := tar.NewReader(gzf)
	filename := ""

	// Iterate through the files in the tarball
	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break // End of tarball
		}
		if err != nil {
			return "", err
		}
		switch header.Typeflag {

		// if its a dir and it doesn't exist create it
		case tar.TypeDir:
			if _, err := os.Stat(header.Name); err != nil {
				if err := os.MkdirAll(header.Name, 0755); err != nil {
					return "", err
				}
			}

		// if it's a file create it
		case tar.TypeReg:
			if strings.Contains(header.Name, path) {
				filename = header.Name
			}
			f, err := os.OpenFile(header.Name, os.O_CREATE|os.O_RDWR, os.FileMode(header.Mode))
			if err != nil {
				return "", err
			}

			// copy over contents
			if _, err := io.Copy(f, tarReader); err != nil {
				return "", err
			}

			// manually close here after each file operation; defering would cause each file close
			// to wait until all operations have completed.
			f.Close()
		}
	}
	if filename != "" {
		return filename, nil
	}

	return "", fmt.Errorf("%s not found in tarball", path)
}

func replaceInFileRegex(path string, patterns map[*regexp.Regexp]string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	content := string(data)
	for re, replacement := range patterns {
		content = re.ReplaceAllString(content, replacement)
	}
	return os.WriteFile(path, []byte(content), 0755)
}

func installRunnerPackage(baseDir string) error {
	// MS removed the runner package installation script. This one puts it back manually
	log.Println("Creating runner package installation script...")

	scriptContent := `#!/bin/bash -e
################################################################################
##  File:  install-runner-package.sh
##  Desc:  Download and Install runner package
################################################################################

# Source the helpers for use with the script
source $HELPER_SCRIPTS/install.sh

download_url=$(resolve_github_release_asset_url "actions/runner" 'test("actions-runner-linux-x64-[0-9]+\\.[0-9]{3}\\.[0-9]+\\.tar\\.gz$")' "latest")
archive_name="${download_url##*/}"
archive_path=$(download_with_retry "$download_url")

mkdir -p /opt/runner-cache
mv "$archive_path" "/opt/runner-cache/$archive_name"
`

	// Write the script to the scripts directory where packer expects it
	scriptPath := baseDir + "/images/ubuntu/scripts/build/install-runner-package.sh"
	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		return fmt.Errorf("failed to create install-runner-package.sh: %w", err)
	}

	log.Println("Runner package installation script created successfully")
	return nil
}

func init() {
	flags := Cmd.Flags()

	flags.BoolVar(
		&args.debug,
		"debug",
		false,
		"Enable debug logging",
	)
	flags.StringVar(
		&args.os,
		"os",
		"ubuntu",
		"Operating System",
	)

	flags.StringVar(
		&args.osVersion,
		"os-version",
		"24.04",
		"Operating System Version",
	)

	flags.StringVar(
		&args.arch,
		"arch",
		"x86",
		"Architecture",
	)

	flags.StringVar(
		&args.bucketName,
		"bucketName",
		"bucket-20250428-1925",
		"Oracle Cloud Infrastructure bucket name",
	)

	flags.StringVar(
		&args.compartmentId,
		"compartmentId",
		"ocid1.compartment.oc1..aaaaaaaa22icap66vxktktubjlhf6oxvfhev6n7udgje2chahyrtq65ga63a",
		"Oracle Cloud Infrastructure compartment ID",
	)

	flags.StringVar(
		&args.namespace,
		"namespace",
		"axtwf1hkrwcy",
		"Oracle Cloud Infrastructure namespace",
	)

	flags.StringVar(
		&args.isoURL,
		"isoURL",
		"https://cloud-images.ubuntu.com/noble/current/noble-server-cloudimg-amd64.img",
		"ISO URL for Packer to use",
	)

	flags.StringVar(
		&args.isoChecksum,
		"isoChecksum",
		"file:https://cloud-images.ubuntu.com/noble/current/SHA256SUMS",
		"ISO Checksum for Packer to use",
	)

	if err := flags.Parse(os.Args[1:]); err != nil {
		log.Fatal(err)
	}

	Cmd.RegisterFlagCompletionFunc("output-format", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return []string{"json", "prom"}, cobra.ShellCompDirectiveDefault
	})

	replacements[`build {
  sources = var.cloud_provider == "aws" ? ["source.amazon-ebs.image"] : ["source.azure-arm.image"]`] = fmt.Sprintf(`variable architecture {
  type        = string
  default     = "amd64"
  description = "Target architecture (amd64 or arm64)"
}

source "qemu" "img" {
  qemu_binary          = var.architecture == "arm64" ? "/usr/bin/qemu-system-aarch64" : "/usr/bin/qemu-system-x86_64"
  efi_boot             = var.architecture == "arm64" ? true : false
  efi_firmware_code    = var.architecture == "arm64" ? "/usr/share/AAVMF/AAVMF_CODE.fd" : ""
  efi_firmware_vars    = var.architecture == "arm64" ? "/usr/share/AAVMF/AAVMF_VARS.fd" : ""
  qemuargs             = var.architecture == "arm64" ? [["-machine", "virt"], ["-cpu", "host"], ["-accel", "kvm"]] : [["-cpu", "host"]]
  vm_name              = "image.raw"
  cd_files             = ["./cloud-init/*"]
  cd_label             = "cidata"
  disk_compression     = true
  disk_image           = true
  iso_url              = "%s"
  iso_checksum         = "%s"
  memory               = 12000
  cpus                 = 6
  output_directory     = "build/"
  accelerator          = "kvm"
  disk_size            = "80G"
  disk_interface       = "virtio-scsi"
  format               = "raw"
  net_device           = "virtio-net"
  boot_wait            = "15s"
  shutdown_command     = "echo 'packer' | sudo -S shutdown -P now"
  ssh_username         = "ubuntu"
  ssh_password         = "ubuntu"
  ssh_timeout          = "60m"
  headless             = true
}

build {
  sources = ["source.qemu.img"]

  provisioner "shell" {
    execute_command = "sudo sh -c '{{ .Vars }} {{ .Path }}'"
    inline = ["touch /etc/waagent.conf"]
  }`, args.isoURL, args.isoChecksum)

	replacements[`provisioner "shell" {
    execute_command = "sudo sh -c '{{ .Vars }} {{ .Path }}'"
    script          = "${path.root}/../scripts/build/list-dpkg.sh"
  }`] = `provisioner "shell" {
    execute_command = "sudo sh -c '{{ .Vars }} {{ .Path }}'"
    script          = "${path.root}/../scripts/build/list-dpkg.sh"
  }

  provisioner "shell" {
    environment_vars = ["TOOLKIT_VERSION=1.17.0-1"]
    execute_command   = "sudo sh -c '{{ .Vars }} {{ .Path }}'"
    inline            = [
      "apt install -y nvidia-driver-570-server nvidia-utils-570-server",
      "curl -fsSL https://nvidia.github.io/libnvidia-container/gpgkey | sudo gpg --dearmor -o /usr/share/keyrings/nvidia-container-toolkit-keyring.gpg",
      "curl -s -L https://nvidia.github.io/libnvidia-container/stable/deb/nvidia-container-toolkit.list | sed 's#deb https://#deb [signed-by=/usr/share/keyrings/nvidia-container-toolkit-keyring.gpg] https://#g' | sudo tee /etc/apt/sources.list.d/nvidia-container-toolkit.list",
      "apt-get update",
      "apt install -y --allow-downgrades nvidia-container-toolkit=$TOOLKIT_VERSION nvidia-container-toolkit-base=$TOOLKIT_VERSION libnvidia-container-tools=$TOOLKIT_VERSION",
      "apt-mark hold nvidia-container-toolkit nvidia-container-toolkit-base libnvidia-container-tools",
      "sed -i '/#accept-nvidia-visible-devices-as-volume-mounts/a accept-nvidia-visible-devices-as-volume-mounts = true' /etc/nvidia-container-runtime/config.toml",
      "go install github.com/NVIDIA/nvkind/cmd/nvkind@latest",
    ]
  }`

	replacements[`"${path.root}/../scripts/build/install-actions-cache.sh",`] = `"${path.root}/../scripts/build/install-actions-cache.sh",
      "${path.root}/../scripts/build/install-runner-package.sh",`

	replacements[`sources = ["source.azure-arm.build_image"]`] = `sources = ["source.azure-arm.build_image", "source.qemu.img"]
		provisioner "shell" {
			execute_command = "sudo sh -c '{{ .Vars }} {{ .Path }}'"
				inline = ["touch /etc/waagent.conf"]
		}`

	// The unversioned linux-oracle meta rolls noble to the 7.0 kernel, which ships no
	// linux-modules-extra; pin noble to the 6.17 HWE line (has modules-extra) instead.
	kernelPkg := "linux-oracle"
	if args.osVersion == "24.04" {
		kernelPkg = "linux-oracle-6.17"
	}
	replacements[`["sleep 30", "if [ -x /usr/sbin/waagent ] && [ -f /etc/waagent.conf ]; then /usr/sbin/waagent -force -deprovision+user; fi && export HISTSIZE=0 && sync"]`] = fmt.Sprintf(`[
				"sleep 30",
				"export HISTSIZE=0 && sync",
				"usermod -aG docker ubuntu",
				"apt install -y libelf-dev %s",
				"apt-get clean",
				"rm -rf /var/lib/apt/lists/*"
			]`, kernelPkg)

	// At this point this is the only Ubuntu-specific hard coded blocks we have left.
	replacements[`destination = "${path.root}/../Ubuntu2404-Readme.md"`] = `only = ["azure-arm.build_image"]
			destination = "${path.root}/../Ubuntu2404-Readme.md"`

	replacements[`destination = "${path.root}/../software-report.json"`] = `only = ["azure-arm.build_image"]
			destination = "${path.root}/../software-report.json"`
}
