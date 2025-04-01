package build

import (
	"errors"
	"fmt"
	"gitee.com/openfuyao/bkeadm/pkg/global"
	"gitee.com/openfuyao/bkeadm/utils"
	"gitee.com/openfuyao/bkeadm/utils/log"
	"os"
	"path"
	"strings"
)

func buildRpms(cfg *BuildConfig, stopChan <-chan struct{}) error {
	// Collect deployment packages
	err := buildFiles(cfg.Files, stopChan)
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to build package %s", err.Error()))
		return err
	}
	err = fileVersionAdaptation()
	if err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to rewrite the file name %s", err.Error()))
		return err
	}
	// tar zxvf rpm.tar.gz
	if err = buildFileRpm(); err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to tar zxvf rpm.tar.gz %s", err.Error()))
		return err
	}
	// Build the rmp source package
	// Duo to the operating system, the yum source can be built only under the corresponding system
	// The default build server is centos7.x
	for _, rpm := range cfg.Rpms {
		select {
		case <-stopChan:
			log.BKEFormat(log.WARN, "build rpm be externally terminated. ")
			return errors.New("build rpm be externally terminated. ")
		default:
		}
		url := rpm.Address
		if !strings.HasSuffix(url, "/") {
			url += "/"
		}
		err := syncPackage(url, rpm.System, rpm.SystemVersion, rpm.SystemArchitecture, rpm.Directory)
		if err != nil {
			log.BKEFormat(log.ERROR, fmt.Sprintf("Failed to collect package %s", err.Error()))
			return err
		}
	}

	if err = global.TarGZ(tmpPackages, fmt.Sprintf("%s/%s", bke, utils.SourceDataFile)); err != nil {
		log.BKEFormat(log.ERROR, fmt.Sprintf("tar %s error %s",
			fmt.Sprintf("%s/%s", bke, utils.SourceDataFile), err.Error()))
		return err
	}
	//if err = utils.Tar(tmpPackages, fmt.Sprintf("%s/%s", bke, utils.SourceDataFile),
	//	false); err != nil {
	//	log.BKEFormat(log.ERROR, fmt.Sprintf("tar %s error %s",
	//		fmt.Sprintf("%s/%s", bke, utils.SourceDataFile), err.Error()))
	//	return err
	//}
	return nil
}

func buildFiles(files []File, stopChan <-chan struct{}) error {
	for _, f := range files {
		select {
		case <-stopChan:
			log.BKEFormat(log.WARN, "build files be externally terminated. ")
			return errors.New("build files be externally terminated. ")
		default:
		}
		url := f.Address
		if !strings.HasSuffix(url, "/") {
			url += "/"
		}
		for _, f1 := range f.Files {
			downloadFile := url + f1
			log.BKEFormat(log.INFO, fmt.Sprintf("Collecting file packages %s", downloadFile))
			err := utils.DownloadFile(downloadFile, path.Join(tmpPackagesFiles, f1))
			if err != nil {
				log.BKEFormat(log.ERROR, fmt.Sprintf("download file %s error %v", downloadFile, err))
				return err
			}
		}
	}
	return nil
}

func syncPackage(url string, systems, versions, architectures, directory []string) error {
	var err error
	for _, s := range systems {
		for _, v := range versions {
			for _, ar := range architectures {
				for _, d := range directory {
					downloadUrl := fmt.Sprintf("%s%s/%s/%s/%s/", url, s, v, ar, d)
					downloadDirectory := path.Join(tmpPackages, s, v, ar, d)
					err = os.MkdirAll(downloadDirectory, 0644)
					if err != nil {
						return err
					}
					log.BKEFormat(log.INFO, fmt.Sprintf("Collect all installation packages under the url %s", downloadUrl))
					err = utils.DownloadAllFiles(downloadUrl, downloadDirectory)
					if err != nil {
						return err
					}
				}
				cmd := fmt.Sprintf("createrepo %s", path.Join(tmpPackages, s, v, ar))
				log.BKEFormat(log.INFO, fmt.Sprintf("Execute the create repo instruction, %s", cmd))
				output, err := global.Command.ExecuteCommandWithOutput("sh", "-c", cmd)
				if err != nil {
					log.BKEFormat(log.ERROR, output)
					return err
				}
			}
		}
	}
	return nil
}

// buildBKEBinary Collect the bke binary file
// The bke naming rules are as follows, example
/*
	bke
	bke_amd64
*/
func buildBkeBinary() (string, error) {
	var version string
	var err error
	files, err := os.ReadDir(tmpPackagesFiles)
	if err != nil {
		return version, err
	}
	bkeBinaryList := []string{}
	for _, f := range files {
		if f.Name() == "bke" || strings.HasPrefix(f.Name(), "bkeadm_") || strings.HasPrefix(f.Name(), "bke_") {
			bkeBinaryList = append(bkeBinaryList, f.Name())
		}
	}
	if len(bkeBinaryList) == 0 {
		log.BKEFormat(log.ERROR, "The files list must contain bke")
		return version, errors.New("the files list must contain bke binary file")
	}

	if len(bkeBinaryList) == 1 {
		sourceBKE := fmt.Sprintf("%s/%s", tmpPackagesFiles, bkeBinaryList[0])
		targetBKE := fmt.Sprintf("%s/bke", usrBin)
		err = utils.CopyFile(sourceBKE, targetBKE)
		if err != nil {
			return version, err
		}
		err = os.Chmod(targetBKE, 0751)
		if err != nil {
			log.BKEFormat(log.ERROR, "Failed to modify the file permission")
			return version, err
		}
		version, err = global.Command.ExecuteCommandWithOutput("sh", "-c", fmt.Sprintf("%s version only", targetBKE))
		if err != nil {
			return version, err
		}
		return version, nil
	}
	for _, bkeName := range bkeBinaryList {
		sourceBKE := fmt.Sprintf("%s/%s", tmpPackagesFiles, bkeName)
		targetBKE := fmt.Sprintf("%s/%s", usrBin, bkeName)
		err = utils.CopyFile(sourceBKE, targetBKE)
		if err != nil {
			return "", err
		}
		err = os.Chmod(targetBKE, 0751)
		if err != nil {
			log.BKEFormat(log.ERROR, "Failed to modify the file permission")
			return "", err
		}
		if len(version) == 0 {
			version, _ = global.Command.ExecuteCommandWithOutput("sh", "-c", fmt.Sprintf("%s version only", targetBKE))
		}
	}
	log.BKEFormat(log.INFO, fmt.Sprintf("The bke binary file version is %s", version))
	return version, nil
}

func buildFileRpm() error {
	entries, err := os.ReadDir(tmpPackagesFiles)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.Name() == utils.RPMDataFile {
			// 解压文件rpm.tar.gz到tmpPackages
			if err = global.UnTarGZ(tmpPackagesFiles+"/"+utils.RPMDataFile, tmpPackages); err != nil {
				log.BKEFormat(log.ERROR, fmt.Sprintf("tar -zxf %s %s error %s",
					tmpPackagesFiles+"/"+utils.RPMDataFile, tmpPackages, err.Error()))
				return err
			}
			err = os.Remove(tmpPackagesFiles + "/" + utils.RPMDataFile)
			if err != nil {
				return err
			}
			return nil
		}
	}
	return nil
}
