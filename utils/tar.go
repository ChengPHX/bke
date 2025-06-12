package utils

import (
	"archive/tar"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.openfuyao.cn/bkeadm/utils/log"
)

func Tar(src, dst string, absolute bool) error {
	// 创建文件
	fw, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer fw.Close()

	// 使用 gzip 压缩
	gw := gzip.NewWriter(fw)
	defer gw.Close()

	// 创建 Tar.Writer 结构
	tw := tar.NewWriter(gw)
	defer tw.Close()

	// 递归处理目录及目录下的所有文件和目录
	return filepath.Walk(src, func(fileName string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		ftr, err := tar.FileInfoHeader(fi, "")
		if err != nil {
			return err
		}

		name := fileName
		if !absolute {
			name = strings.TrimPrefix(fileName, src)
		}
		ftr.Name = strings.TrimPrefix(name, string(filepath.Separator))

		if err := tw.WriteHeader(ftr); err != nil {
			return err
		}

		if !fi.Mode().IsRegular() {
			return nil
		}

		fr, err := os.Open(fileName)
		if err != nil {
			return err
		}
		defer fr.Close()

		n, err := io.Copy(tw, fr)
		if err != nil {
			return err
		}

		log.Debugf("Package %s successfully, write %d bytes of data\n", fileName, n)
		return nil
	})
}

func UnTar(src, dst string) error {
	fr, err := os.Open(src)
	if err != nil {
		return err
	}
	defer fr.Close()

	gr, err := gzip.NewReader(fr)
	if err != nil {
		return err
	}
	defer gr.Close()

	tr := tar.NewReader(gr)
	for {
		ftr, err := tr.Next()
		switch {
		case err == io.EOF:
			return nil
		case err != nil:
			return err
		case ftr == nil:
			continue
		}

		dstFileDir := filepath.Join(dst, ftr.Name)
		switch ftr.Typeflag {
		case tar.TypeDir:
			if !IsDir(dstFileDir) {
				if err := os.MkdirAll(dstFileDir, 0775); err != nil {
					return err
				}
			}
		case tar.TypeReg:
			file, err := os.OpenFile(dstFileDir, os.O_CREATE|os.O_RDWR, os.FileMode(ftr.Mode))
			if err != nil {
				return err
			}
			n, err := io.Copy(file, tr)
			if err != nil {
				return err
			}
			log.Debugf("unpack: %s, number of characters %d \n", dstFileDir, n)
			file.Close()
		}
	}

}
