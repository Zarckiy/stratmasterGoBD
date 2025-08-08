package reports

import (
	"archive/zip"
	"io"
	"log/slog"
	"os"
	"sort"
	"stratmastergodb/internal/config"
	db "stratmastergodb/internal/database"
	"stratmastergodb/internal/logic/gas"
	"stratmastergodb/internal/logic/nodes"
	"stratmastergodb/internal/logic/staff"
	"strconv"
	"time"

	"github.com/xuri/excelize/v2"
)

// makeFileReport создает файл отчета в формате Excel узлы и персонал
func makeFileReport(data *nodes.Nodes, nameFile string, staffData *staff.RespStaff, log *slog.Logger, staffDB []staff.RespStaffNotLocation, timezone string) {
	var sheetName string = "Данные"
	numCols := 80 // 8 столбцов

	if data == nil {
		log.Error("makeFileReport: data = 0 для " + nameFile)
		return
	}

	location, err := time.LoadLocation(timezone)
	if err != nil {
		log.Error("Ошибка загрузки часового пояса: ", slog.String("error", err.Error()))
		location = time.UTC // Используем UTC по умолчанию
	}

	//строка для начала заголовков
	rowStart := "2"
	rowH2 := "3"

	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			log.Error("Ошибка при закрытии файла", slog.String("error", err.Error()))
		}
	}()

	//формирование стилей

	styleForText, styleForH, err := createReportStyles(f)
	if err != nil {
		log.Error("Ошибка при создании стиля для текста", slog.String("error", err.Error()))
	}

	styleForSvodText, err := f.NewStyle(&excelize.Style{

		Font: &excelize.Font{
			Bold:  true,
			Color: "006400",
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"006400"},
			Pattern: 1,
		},
	})
	if err != nil {
		log.Error("Ошибка при создании стиля для текста", slog.String("error", err.Error()))
	}
	//лист для отображения данных
	f.NewSheet(sheetName)

	//разлиновываем
	f.SetColWidth("Sheet1", "A", "DI", 4.0)
	f.SetCellStyle("Sheet1", "A1", "BO37", styleForSvodText)
	//Замена ЭП
	f.SetColWidth(sheetName, "A", "A", 3.29)  // ПП
	f.SetColWidth(sheetName, "B", "B", 7.50)  // ИД
	f.SetColWidth(sheetName, "C", "C", 9.29)  // Вольтаж
	f.SetColWidth(sheetName, "D", "D", 14.0)  // Горизонт
	f.SetColWidth(sheetName, "E", "E", 24.71) // Участок

	f.SetCellStyle(sheetName, "A"+rowH2, "E1000", styleForText)   // Применяем стиль к диапазону ячеек
	f.SetCellStyle(sheetName, "A"+rowStart, "E"+rowH2, styleForH) // Применяем стиль к диапазону ячеек

	f.SetColWidth(sheetName, "F", "F", 1.5) // Отступ

	// Узлы не на связи
	f.SetColWidth(sheetName, "G", "G", 3.29)  // ПП
	f.SetColWidth(sheetName, "H", "H", 7.50)  // ИД
	f.SetColWidth(sheetName, "I", "I", 16.50) // Имя узла
	f.SetColWidth(sheetName, "J", "J", 19.50) // Паследний хартбит
	f.SetColWidth(sheetName, "K", "K", 13.50) // Горизонт
	f.SetColWidth(sheetName, "L", "L", 27.50) // Участок

	f.SetCellStyle(sheetName, "G"+rowH2, "L1000", styleForText)   // Применяем стиль к диапазону ячеек
	f.SetCellStyle(sheetName, "G"+rowStart, "L"+rowH2, styleForH) // Применяем стиль к диапазону ячеек

	f.SetColWidth(sheetName, "M", "M", 1.5) // Отступ
	// Метки без локаций
	f.SetColWidth(sheetName, "N", "N", 3.29)  // ПП
	f.SetColWidth(sheetName, "O", "O", 16.50) // Имя
	f.SetColWidth(sheetName, "P", "P", 6.50)  // ИД
	f.SetColWidth(sheetName, "Q", "Q", 19.50) //последний хартбит
	f.SetColWidth(sheetName, "R", "R", 13.50) // Горизонт
	f.SetColWidth(sheetName, "S", "S", 27.50) // Участок

	f.SetCellStyle(sheetName, "N"+rowH2, "S1000", styleForText)   // Применяем стиль к диапазону ячеек
	f.SetCellStyle(sheetName, "N"+rowStart, "S"+rowH2, styleForH) // Применяем стиль к диапазону ячеек

	f.SetColWidth(sheetName, "T", "T", 2) // Отступ
	// Узлы к проверке / релокации
	f.SetColWidth(sheetName, "U", "U", 5)  // ПП
	f.SetColWidth(sheetName, "V", "V", 10) // ИД
	f.SetColWidth(sheetName, "W", "W", 2)  // простой в минутах
	f.SetColWidth(sheetName, "X", "X", 5)  // средний уровень сигнала

	f.SetCellStyle(sheetName, "U"+rowH2, "X1000", styleForText)   // Применяем стиль к диапазону ячеек
	f.SetCellStyle(sheetName, "U"+rowStart, "X"+rowH2, styleForH) // Применяем стиль к диапазону ячеек

	f.SetColWidth(sheetName, "Y", "Y", 10) // Отступ
	// Коммутаторы с ошибками
	f.SetColWidth(sheetName, "Z", "Z", 10)   //имя коммутатора
	f.SetColWidth(sheetName, "AA", "AA", 10) // Отсутствует входное напряжение
	f.SetColWidth(sheetName, "AB", "AB", 10) // Низкий уровень заряда батареи
	f.SetColWidth(sheetName, "AC", "AC", 10) // Не доступен

	// f.SetCellStyle(sheetName, "Z"+rowH2, "Z1000", styleForText)    // Применяем стиль к диапазону ячеек
	// f.SetCellStyle(sheetName, "Z"+rowStart, "AC"+rowH2, styleForH) // Применяем стиль к диапазону ячеек

	//объединяем ячейки для заголовка

	if err := f.MergeCell(sheetName, "A"+rowStart, "E"+rowStart); err != nil {
		log.Error("Ошибка при объединении ячеек", slog.String("A", rowStart), slog.String("E", rowStart), slog.String("error", err.Error()))
	}

	if err := f.MergeCell(sheetName, "G"+rowStart, "L"+rowStart); err != nil {
		log.Error("Ошибка при объединении ячеек", slog.String("G", rowStart), slog.String("L", rowStart), slog.String("error", err.Error()))
	}

	if err := f.MergeCell(sheetName, "N"+rowStart, "S"+rowStart); err != nil {
		log.Error("Ошибка при объединении ячеек", slog.String("N", rowStart), slog.String("S", rowStart), slog.String("error", err.Error()))
	}

	if err := f.MergeCell(sheetName, "U"+rowStart, "X"+rowStart); err != nil {
		log.Error("Ошибка при объединении ячеек", slog.String("U", rowStart), slog.String("X", rowStart), slog.String("error", err.Error()))
	}

	// if err := f.MergeCell(sheetName, "Z"+rowStart, "AC"+rowStart); err != nil {
	// 	log.Error("Ошибка при объединении ячеек", slog.String("Z", rowStart), slog.String("AC", rowStart), slog.String("error", err.Error()))
	// }

	// if err := f.MergeCell(sheetName, "AE"+rowStart, "AF"+rowStart); err != nil {
	// 	log.Error("Ошибка при объединении ячеек", slog.String("AE", rowStart), slog.String("AF", rowStart), slog.String("error", err.Error()))
	// }

	// заголовоки
	//Замена ЭП
	f.SetCellStr(sheetName, "A"+rowStart, "Замена ЭП")
	// №	id	Напряжение	горизонт 	участок
	f.SetCellStr(sheetName, "A"+rowH2, "№")
	f.SetCellStr(sheetName, "B"+rowH2, "Id")
	f.SetCellStr(sheetName, "C"+rowH2, "Вольтаж")
	f.SetCellStr(sheetName, "D"+rowH2, "Горизонт")
	f.SetCellStr(sheetName, "E"+rowH2, "Участок")
	//Узлы не на связи
	f.SetCellStr(sheetName, "G"+rowStart, "Узлы не на связи")
	// №	id	Имя	последний hardbeet	горизонт	участок
	f.SetCellStr(sheetName, "G"+rowH2, "№")
	f.SetCellStr(sheetName, "H"+rowH2, "Id")
	f.SetCellStr(sheetName, "I"+rowH2, "Имя")
	f.SetCellStr(sheetName, "J"+rowH2, "Последний hardbeet")
	f.SetCellStr(sheetName, "K"+rowH2, "Горизонт")
	f.SetCellStr(sheetName, "L"+rowH2, "Участок")

	f.SetCellStr(sheetName, "N"+rowStart, "Метки без локаций")
	//№	имя	id	последний location	горизонт	участок
	f.SetCellStr(sheetName, "N"+rowH2, "№")
	f.SetCellStr(sheetName, "O"+rowH2, "Имя")
	f.SetCellStr(sheetName, "P"+rowH2, "Id")
	f.SetCellStr(sheetName, "Q"+rowH2, "Последний hardbeet")
	f.SetCellStr(sheetName, "R"+rowH2, "Горизонт")
	f.SetCellStr(sheetName, "S"+rowH2, "Участок")

	f.SetCellStr(sheetName, "U"+rowStart, "Узлы к проверке / релокации")
	//№	id	простой мин. ~	Средний уровень сигнала
	f.SetCellStr(sheetName, "U"+rowH2, "№")
	f.SetCellStr(sheetName, "V"+rowH2, "Id")
	f.SetCellStr(sheetName, "W"+rowH2, "простой мин. ~")
	f.SetCellStr(sheetName, "X"+rowH2, "Средний уровень сигнала")

	// f.SetCellStr(sheetName, "Z"+rowStart, "Коммутаторы с ошибками")
	// f.SetCellStr(sheetName, "AE"+rowStart, "Манипуляции диспетчера с системой")

	// Добавляем данные в таблицу ЭП
	// Преобразуем строку rowStart в int
	chForAll, err := strconv.Atoi(rowH2)
	if err != nil {
		log.Error("Ошибка при преобразовании строки в число", slog.String("value", rowH2), slog.String("error", err.Error()))
		return
	}
	chForAll += 1

	var nodeBat nodes.BatForExel
	var nodeBats []nodes.BatForExel

	PP := 1
	if data != nil {
		if data.NodeCBat != nil {
			for _, row := range data.NodeCBat {
				nodeBat.Id = PP
				nodeBat.SoursAdress = int32(row.SourceNodeAddress)
				nodeBat.Voltage = row.BatteryVoltage
				nodeBat.Horizont = row.Layer_name
				nodeBat.Loc = row.Sector_name

				nodeBats = append(nodeBats, nodeBat)
				PP++
			}
		}
	}

	if data != nil {
		if data.NodeCBat25 != nil {
			for _, row := range data.NodeCBat25 {
				nodeBat.Id = PP
				nodeBat.SoursAdress = int32(row.SourceNodeAddress)
				nodeBat.Voltage = row.BatteryVoltage
				nodeBat.Horizont = row.Layer_name
				nodeBat.Loc = row.Sector_name

				nodeBats = append(nodeBats, nodeBat)
				PP++
			}
		}
	}

	ch := chForAll
	// stolbec := 1
	// данные по ЭП ниже порогового значения
	for _, row := range nodeBats {

		rowData := []interface{}{
			row.Id,
			row.SoursAdress,
			row.Voltage,
			row.Horizont,
			row.Loc,
		}

		cell, err := excelize.CoordinatesToCellName(1, ch)
		if err != nil {
			log.Error("Ошибка при преобразовании координат:", slog.String("error", err.Error()))
			return
		}

		if err := f.SetSheetRow(sheetName, cell, &rowData); err != nil {
			log.Error("Ошибка при добавлении строки:", slog.String("error", err.Error()))
			return
		}
		ch++
	}

	//Узлы не на связи

	var nodeA nodes.NodeNotWorkForExel
	var nodeAs []nodes.NodeNotWorkForExel

	ch = chForAll

	PP = 1
	if data != nil {
		if data.NotWorkingA != nil {
			for _, row := range data.NotWorkingA {
				// nodeA.Id = PP
				nodeA.SourceNodeAddress = int64(row.SourceNodeAddress)
				nodeA.Horizont = row.Layer_name
				nodeA.Loc = row.Sector_name
				nodeA.LastHardbitInt = row.Heartbeat
				nodeA.LastHardbitString = time.UnixMilli(row.Heartbeat).In(location).Format("02.01.2006 15:04:05")
				nodeA.NodeName = row.Name

				nodeAs = append(nodeAs, nodeA)
				// PP++
			}
		}
	}
	if data != nil {
		if data.NotWorkingC != nil {
			for _, row := range data.NotWorkingC {
				// nodeA.Id = PP
				nodeA.SourceNodeAddress = int64(row.SourceNodeAddress)
				nodeA.Horizont = row.Layer_name
				nodeA.Loc = row.Sector_name
				nodeA.LastHardbitInt = row.Heartbeat
				nodeA.LastHardbitString = time.UnixMilli(row.Heartbeat).In(location).Format("02.01.2006 15:04:05")
				nodeA.NodeName = row.Name

				nodeAs = append(nodeAs, nodeA)
				// PP++
			}
		}
	}

	sort.Slice(nodeAs, func(i, j int) bool {
		return nodeAs[i].LastHardbitInt < nodeAs[j].LastHardbitInt
	})

	for i := range nodeAs {
		nodeAs[i].Id = PP // Изменяем оригинальный элемент
		PP++
	}

	for _, row := range nodeAs {

		rowData := []interface{}{
			row.Id,
			row.SourceNodeAddress,
			row.NodeName,
			row.LastHardbitString,
			row.Horizont,
			row.Loc,
		}

		cell, err := excelize.CoordinatesToCellName(7, ch)
		if err != nil {
			log.Error("Ошибка при преобразовании координат:", slog.String("error", err.Error()))
			return
		}

		if err := f.SetSheetRow(sheetName, cell, &rowData); err != nil {
			log.Error("Ошибка при добавлении строки:", slog.String("error", err.Error()))
			return
		}
		ch++
	}

	// Метки без локаций

	var staffForExel staff.StaffNotLocForExel
	var staffForExels []staff.StaffNotLocForExel

	PP = 1
	ch = chForAll

	for _, row := range staffDB {

		staffForExel.ExternalId = int64(row.ExternalID)
		staffForExel.Name = row.NameStaff
		staffForExel.LastHardbitInt = row.TimeStamp
		staffForExel.LastHardbitString = time.UnixMilli(row.TimeStamp).In(location).Format("02.01.2006 15:04:05")
		staffForExel.Horizont = row.Horizont
		staffForExel.Loc = row.Loc

		staffForExels = append(staffForExels, staffForExel)
	}

	sort.Slice(staffForExels, func(i, j int) bool {
		return staffForExels[i].LastHardbitInt < staffForExels[j].LastHardbitInt
	})

	for i := range staffForExels {
		staffForExels[i].Id = PP
		PP++
	}

	for _, row := range staffForExels {

		rowData := []interface{}{
			row.Id,
			row.Name,
			row.ExternalId,
			row.LastHardbitString,
			row.Horizont,
			row.Loc,
		}

		cell, err := excelize.CoordinatesToCellName(14, ch)
		if err != nil {
			log.Error("Ошибка при преобразовании координат:", slog.String("error", err.Error()))
			return
		}

		if err := f.SetSheetRow(sheetName, cell, &rowData); err != nil {
			log.Error("Ошибка при добавлении строки:", slog.String("error", err.Error()))
			return
		}
		ch++
	}
	prepareColomWith(f, sheetName, numCols)
	//Узлы к проверке / релокации

	//  -------------------------------
	// Коммутаторы с ошибками

	// ----------------------------------

	//Данные для графиков

	//Гафик для ЭП

	for idx, row := range [][]interface{}{
		{nil, "Всего узлов", "Требует замены"},
		{"s", len(data.NodeC), len(data.NodeCBat) + len(data.NodeCBat25)},
	} {
		cell, err := excelize.CoordinatesToCellName(16, idx+1)
		if err != nil {
			log.Error("Ошибка при преобразовании координат:", slog.String("error", err.Error()))
			return
		}
		if err := f.SetSheetRow("Sheet1", cell, &row); err != nil {
			log.Error("Ошибка при добавлении строки:", slog.String("error", err.Error()))
			return
		}

	}

	// Добавляем 3D-график
	if err := f.AddChart("Sheet1", "Q2", &excelize.Chart{
		Type: excelize.Pie,
		Series: []excelize.ChartSeries{
			{
				Name:       "Bat",
				Categories: "Sheet1!$Q$1:$R$1",
				Values:     "Sheet1!$Q$2:$R$2",
			},
		},
		Title: []excelize.RichTextRun{
			{
				Text: "Состояние ЭП",
			},
		},
		PlotArea: excelize.ChartPlotArea{
			ShowPercent: true,
		},
	}); err != nil {

		log.Error("Ошибка при добавлении графика:", slog.String("error", err.Error()))
		return
	}

	// График для Узлов

	for idx, row := range [][]interface{}{
		{nil, "Всего узлов", "Нет связи"},
		{"s", len(data.NodeA) + len(data.NodeC), len(data.NotWorkingA) + len(data.NotWorkingC)},
	} {
		cell, err := excelize.CoordinatesToCellName(1, idx+1)
		if err != nil {
			log.Error("Ошибка при преобразовании координат:", slog.String("error", err.Error()))
			return
		}
		if err := f.SetSheetRow("Sheet1", cell, &row); err != nil {
			log.Error("Ошибка при добавлении строки:", slog.String("error", err.Error()))
			return
		}

	}

	// Добавляем 3D-график
	if err := f.AddChart("Sheet1", "B2", &excelize.Chart{
		Type: excelize.Pie,
		Series: []excelize.ChartSeries{
			{
				Name:       "Nodes",
				Categories: "Sheet1!$B$1:$C$1",
				Values:     "Sheet1!$B$2:$C$2",
			},
		},
		Title: []excelize.RichTextRun{
			{
				Text: "Состояние Узлов",
			},
		},
		PlotArea: excelize.ChartPlotArea{
			ShowPercent: true,
		},
	}); err != nil {
		log.Error("Ошибка при добавлении графика:", slog.String("error", err.Error()))
		return
	}

	// График для Меток

	for idx, row := range [][]interface{}{
		{nil, "Всего Меток", "Нет связи"},
		{"s", len(staffData.Data), len(staffDB)},
	} {
		cell, err := excelize.CoordinatesToCellName(32, idx+1)
		if err != nil {
			log.Error("Ошибка при преобразовании координат:", slog.String("error", err.Error()))
			return
		}
		if err := f.SetSheetRow("Sheet1", cell, &row); err != nil {
			log.Error("Ошибка при добавлении строки:", slog.String("error", err.Error()))
			return
		}

	}

	// Добавляем 3D-график
	if err := f.AddChart("Sheet1", "AF2", &excelize.Chart{
		Type: excelize.Pie,
		Series: []excelize.ChartSeries{
			{
				Name:       "Nodes",
				Categories: "Sheet1!$AG$1:$AH$1",
				Values:     "Sheet1!$AG$2:$AH$2",
			},
		},
		Title: []excelize.RichTextRun{
			{
				Text: "Состояние Меток",
			},
		},
		PlotArea: excelize.ChartPlotArea{
			ShowPercent: true,
		},
	}); err != nil {
		log.Error("Ошибка при добавлении графика:", slog.String("error", err.Error()))
		return
	}

	// Сохраняем файл
	if err := f.SaveAs(nameFile + "_node.xlsx"); err != nil {
		log.Error("Ошибка при сохранении файла", slog.String("error", err.Error()))
	}
}

func GenerateReportsNodes(cfg *config.Config, data map[string]*nodes.Nodes, staffAll map[string]*staff.RespStaff, db *db.SQLDatabase, log *slog.Logger) {
	arrNames := []string{}
	staffNotLoc, err := staff.GetNotLoccationStaffBD(db, log)
	if err != nil {
		log.Error("Ошибка получения данных по меткам из БД: ", slog.String("error", err.Error()))
		return
	}
	mapStaffNotLoc := staff.DivisionLampByObject(staffNotLoc)
	if data != nil {
		for _, val := range cfg.Api {
			if val.Many {
				for _, valName := range val.ManyName {
					makeFileReport(data[valName.Name], valName.NameRus, staffAll[valName.Name], log, mapStaffNotLoc[valName.Name], val.TimeZone)
					arrNames = append(arrNames, valName.Name)
				}
			} else {
				makeFileReport(data[val.Name], val.NameRus, staffAll[val.Name], log, mapStaffNotLoc[val.Name], val.TimeZone)
				arrNames = append(arrNames, val.Name)
			}
		}
	} else {
		log.Error("Нет данных по объекту")
	}

	ArchiveFile(cfg, log, "node")
}

// функция архивирования подготовленных файлов только по конфигу
func ArchiveFile(cfg *config.Config, log *slog.Logger, nameArh string) {
	// Получаем текущую дату
	currentDate := time.Now()
	// Форматируем дату в строку
	dateString := currentDate.Format("02-01-2006")
	// Формируем имя файла архива

	archiveFileName := "Reports_" + nameArh + "_" + dateString + ".zip"

	// Создаем новый zip-архив
	zipFile, err := os.Create(archiveFileName)
	if err != nil {
		log.Error("Ошибка создания zip-архива: ", slog.String("error", err.Error()))
		return
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	for _, val := range cfg.Api {
		if val.Many {
			for _, valName := range val.ManyName {
				fileName := valName.NameRus + "_" + nameArh + ".xlsx"
				err = addToZip(zipWriter, fileName)
				if err != nil {
					log.Error("Ошибка добавления файла в zip-архив: ", slog.String("error", err.Error()))
					return
				}
			}
		} else {
			fileName := val.NameRus + "_" + nameArh + ".xlsx"
			err = addToZip(zipWriter, fileName)
			if err != nil {
				log.Error("Ошибка добавления файла в zip-архив: ", slog.String("error", err.Error()))
				return
			}
		}

	}

	log.Info("Архивирование завершено успешно")
}

// addToZip добавляет файл в zip-архив.
func addToZip(zipWriter *zip.Writer, fileName string) error {
	// Открываем файл для чтения
	file, err := os.Open(fileName)
	if err != nil {
		return err
	}
	defer file.Close()

	// Создаем запись в zip-архиве
	writer, err := zipWriter.Create(fileName)
	if err != nil {
		return err
	}

	// Копируем содержимое файла в запись архива
	_, err = io.Copy(writer, file)
	if err != nil {
		return err
	}

	return nil
}

func DeleteFile(nameFile string, log *slog.Logger) {
	// Удаляем файл
	err := os.Remove(nameFile)
	if err != nil {
		log.Error("Ошибка удаления файла:", slog.String("error", err.Error()))
	} else {
		log.Info("Файл успешно удален:", slog.String("", nameFile))
	}
}

// makeFileReportBat создает файл отчета в формате Excel время замены ЭП по узлам
func makeFileReportBat(nodeBats []nodes.NodeBatsForExel, log *slog.Logger, timezone string, nameFile string) {

	var sheetName string = "Данные"
	numCols := 8 // 8 столбцов

	location, err := time.LoadLocation(timezone)
	if err != nil {
		log.Error("Ошибка загрузки часового пояса: ", slog.String("error", err.Error()))
		location = time.UTC // Используем UTC по умолчанию
	}
	//подготовить данные для вставки
	PP := 1
	for i := range nodeBats {
		nodeBats[i].Id = PP
		nodeBats[i].FirstDataString = time.UnixMilli(nodeBats[i].FirstDataInt).In(location).Format("02.01.2006 15:04:05")
		nodeBats[i].SecondDateString = time.UnixMilli(nodeBats[i].SecondDateInt).In(location).Format("02.01.2006 15:04:05")
		nodeBats[i].CalcDateString = time.UnixMilli(nodeBats[i].CalcDateInt).In(location).Format("02.01.2006 15:04:05")
		nodeBats[i].NotWorkTime = nodeBats[i].NotWorkTime / 1000
		PP++
	}

	//подготовить exl файл для каждого объекта
	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			log.Error("Ошибка при закрытии файла", slog.String("error", err.Error()))
		}
	}()

	//переименовать лист
	if err := f.SetSheetName("Sheet1", sheetName); err != nil {
		log.Error("Ошибка при переименовании листа", slog.String("error", err.Error()))
		return
	}
	//определить стиль
	styleForText, styleForH, err := createReportStyles(f)
	if err != nil {
		log.Error("Ошибка при создании стиля для текста", slog.String("error", err.Error()))
	}

	//создать заголовки

	for idx, row := range [][]interface{}{
		{"№", "Id", "Дата начала измерения", "Заряд на начало ", "Дата замены ЭП", "Заряд при замене", "Время простоя", "Дата подсчета"},
	} {
		cell, err := excelize.CoordinatesToCellName(1, idx+1)
		if err != nil {
			log.Error("Ошибка при преобразовании координат:", slog.String("error", err.Error()))
			return
		}
		cell2, err := excelize.CoordinatesToCellName(len(row), idx+1)
		if err != nil {
			log.Error("Ошибка при преобразовании координат:", slog.String("error", err.Error()))
			return
		}
		if err := f.SetSheetRow(sheetName, cell, &row); err != nil {
			log.Error("Ошибка при добавлении строки:", slog.String("error", err.Error()))
			return
		}
		f.SetCellStyle(sheetName, cell, cell2, styleForH)

	}

	//вставить данные

	for idx, row := range nodeBats {

		rowData := []interface{}{
			row.Id,
			row.SourceNodeAddress,
			row.FirstDataString,
			row.BatVolFirst,
			row.SecondDateString,
			row.BatVolSecond,
			row.NotWorkTime,
			row.CalcDateString,
		}

		cell, err := excelize.CoordinatesToCellName(1, idx+2)
		if err != nil {
			log.Error("Ошибка при преобразовании координат:", slog.String("error", err.Error()))
			return
		}
		cell2, err := excelize.CoordinatesToCellName(len(rowData), idx+2)
		if err != nil {
			log.Error("Ошибка при преобразовании координат:", slog.String("error", err.Error()))
			return
		}
		if err := f.SetSheetRow(sheetName, cell, &rowData); err != nil {
			log.Error("Ошибка при добавлении строки:", slog.String("error", err.Error()))
			return
		}
		f.SetCellStyle(sheetName, cell, cell2, styleForText)
	}

	prepareColomWith(f, sheetName, numCols)

	if err := f.SaveAs(nameFile + "_bat.xlsx"); err != nil {
		log.Error("Ошибка при сохранении файла", slog.String("error", err.Error()))
	}
	//отправить zip файл клиенту

	//удалить временные файлы
}

func GenerateReportsBat(cfg *config.Config, db *db.SQLDatabase, log *slog.Logger) {

	//получить из БД данные по узлам
	nodeBats, err := nodes.GetNodeBats(db, log)
	if err != nil {
		log.Error("Ошибка получения данных по узлам из БД: ", slog.String("error", err.Error()))
		return
	}

	nodeBatsMap := nodes.DivisionNodeBatsByObject(nodeBats)

	for _, val := range cfg.Api {
		makeFileReportBat(nodeBatsMap[val.Name], log, val.TimeZone, val.NameRus)
	}
	//заархивировать все файлы в один zip файл
	ArchiveFile(cfg, log, "bat")
}

func GenerateReportsGas(cfg *config.Config, log *slog.Logger, db *db.SQLDatabase) {

	gasData, err := gas.SelectGasBD(db, log, cfg)
	if err != nil {
		log.Error("Ошибка при получении данных из базы", slog.String("error", err.Error()))
		// http.Error(w, "Ошибка при получении данных из базы: "+err.Error(), http.StatusInternalServerError)
		return
	}
	gasDataMap := gas.DivisionGasByObject(gasData)

	for _, val := range cfg.Api {
		makeFileReportGas(gasDataMap[val.Name], log, val.TimeZone, val.NameRus)
	}
	ArchiveFile(cfg, log, "gas")
}

func makeFileReportGas(gasDataMap []gas.GasDataBD, log *slog.Logger, timezone, nameFile string) {

	var sheetName string = "Данные"
	numCols := 8 // 8 столбцов

	location, err := time.LoadLocation(timezone)
	if err != nil {
		log.Error("Ошибка загрузки часового пояса: ", slog.String("error", err.Error()))
		location = time.UTC // Используем UTC по умолчанию
	}
	//подготовить данные для вставки

	// var gasData []gas.GasDataForExel
	gasData := make([]gas.GasDataForExel, len(gasDataMap))

	sort.Slice(gasDataMap, func(i, j int) bool {
		return gasDataMap[i].Timestamp < gasDataMap[j].Timestamp
	})

	PP := 1
	for i := range gasDataMap {
		gasData[i].Id = PP
		gasData[i].ExternalID = gasDataMap[i].ExternalID
		gasData[i].NameStaff = gasDataMap[i].NameStaff
		gasData[i].TimeStampString = time.UnixMilli(gasDataMap[i].Timestamp).In(location).Format("02.01.2006 15:04:05")
		gasData[i].TypeGas = gasDataMap[i].TypeGas
		gasData[i].Value = gasDataMap[i].Value
		gasData[i].NodeID = gasDataMap[i].NodeID

		PP++
	}

	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			log.Error("Ошибка при закрытии файла", slog.String("error", err.Error()))
		}
	}()

	//определить стиль
	styleForText, styleForH, err := createReportStyles(f)
	if err != nil {
		log.Error("Ошибка при создании стиля для текста", slog.String("error", err.Error()))
	}

	//переименовать лист
	if err := f.SetSheetName("Sheet1", sheetName); err != nil {
		log.Error("Ошибка при переименовании листа", slog.String("error", err.Error()))
		return
	}

	for idx, row := range [][]interface{}{
		{"№", "External ID", "Временная метка", "Имя", "Тип газа", "Значение", "Сильнейший узел"},
	} {
		cell, err := excelize.CoordinatesToCellName(1, idx+1)
		if err != nil {
			log.Error("Ошибка при преобразовании координат:", slog.String("error", err.Error()))
			return
		}
		cell2, err := excelize.CoordinatesToCellName(len(row), idx+1)
		if err != nil {
			log.Error("Ошибка при преобразовании координат:", slog.String("error", err.Error()))
			return
		}
		if err := f.SetSheetRow(sheetName, cell, &row); err != nil {
			log.Error("Ошибка при добавлении строки:", slog.String("error", err.Error()))
			return
		}
		f.SetCellStyle(sheetName, cell, cell2, styleForH)

	}

	for idx, row := range gasData {

		rowData := []interface{}{
			row.Id,
			row.ExternalID,
			row.TimeStampString,
			row.NameStaff,
			row.TypeGas,
			row.Value,
			row.NodeID,
		}
		cell, err := excelize.CoordinatesToCellName(1, idx+2)
		if err != nil {
			log.Error("Ошибка при преобразовании координат:", slog.String("error", err.Error()))
			return
		}
		cell2, err := excelize.CoordinatesToCellName(len(rowData), idx+2)
		if err != nil {
			log.Error("Ошибка при преобразовании координат:", slog.String("error", err.Error()))
			return
		}
		if err := f.SetSheetRow(sheetName, cell, &rowData); err != nil {
			log.Error("Ошибка при добавлении строки:", slog.String("error", err.Error()))
			return
		}
		f.SetCellStyle(sheetName, cell, cell2, styleForText)

	}

	prepareColomWith(f, sheetName, numCols)

	if err := f.SaveAs(nameFile + "_gas.xlsx"); err != nil {
		log.Error("Ошибка при сохранении файла", slog.String("error", err.Error()))
	}
}

func GenerateReportsLampOFNode(lampOfNode map[int]map[int]*staff.ListItem, log *slog.Logger, cfg *config.Config, object int, nodeId int) {
	makeFileReportLampOfNode(lampOfNode, log, cfg, object, nodeId)
}

func makeFileReportLampOfNode(lampOfNode map[int]map[int]*staff.ListItem, log *slog.Logger, cfg *config.Config, objectId int, nodeId int) {

	location, err := time.LoadLocation(cfg.Api[objectId].TimeZone)
	var sheetName string = "Данные"
	numCols := 8 // 8 столбцов
	if err != nil {
		log.Error("Ошибка загрузки часового пояса: ", slog.String("error", err.Error()))
		location = time.UTC // Используем UTC по умолчанию,
	}
	//подготовить данные для вставки

	var lampOfNodeForExel staff.StaffOfNodeForExel
	var lampOfNodeForExels []staff.StaffOfNodeForExel
	var layerName string

	PP := 1
	// NodeID := 0
	for NodeIdRange, row := range lampOfNode {
		for _, row2 := range row {
			lampOfNodeForExel.DateInt = row2.Timestamp
			lampOfNodeForExel.NodeName = row2.LoudestNodeName
			lampOfNodeForExel.Tabel = row2.Human.TabelNumber
			lampOfNodeForExel.LampID = int64(NodeIdRange)
			lampOfNodeForExel.Name = row2.Human.Name
			lampOfNodeForExel.PositionName = *row2.Human.PositionName
			lampOfNodeForExel.LayerName = row2.Layer.Name
			lampOfNodeForExel.Service = row2.Human.Sector

			lampOfNodeForExels = append(lampOfNodeForExels, lampOfNodeForExel)

			if layerName == "" {
				layerName = row2.Layer.Name
			}
		}
		// NodeID = NodeIdRange
	}

	sort.Slice(lampOfNodeForExels, func(i, j int) bool {
		return lampOfNodeForExels[i].DateInt < lampOfNodeForExels[j].DateInt
	})

	for i := range lampOfNodeForExels {
		lampOfNodeForExels[i].Id = PP
		lampOfNodeForExels[i].DateString = time.UnixMilli(lampOfNodeForExels[i].DateInt).In(location).Format("02.01.2006 15:04:05")

		PP++
	}
	//подготовить exl файл для каждого объекта
	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			log.Error("Ошибка при закрытии файла", slog.String("error", err.Error()))
		}
	}()

	//переименовать лист
	if err := f.SetSheetName("Sheet1", sheetName); err != nil {
		log.Error("Ошибка при переименовании листа", slog.String("error", err.Error()))
		return
	}
	//определить стиль
	styleForText, styleForH, err := createReportStyles(f)
	if err != nil {
		log.Error("Ошибка при создании стиля для текста", slog.String("error", err.Error()))
	}

	//создать заголовки

	for idx, row := range [][]interface{}{
		{"Результат для узла:", nodeId, "Слой:", layerName},
		{"№", "Id", "Табельный номер", "Имя", "Сильнейший узел", "Время локации", "Участок", "Должность"},
	} {
		cell, err := excelize.CoordinatesToCellName(1, idx+1)
		if err != nil {
			log.Error("Ошибка при преобразовании координат:", slog.String("error", err.Error()))
			return
		}
		cell2, err := excelize.CoordinatesToCellName(len(row), idx+2)
		if err != nil {
			log.Error("Ошибка при преобразовании координат:", slog.String("error", err.Error()))
			return
		}
		if err := f.SetSheetRow(sheetName, cell, &row); err != nil {
			log.Error("Ошибка при добавлении строки:", slog.String("error", err.Error()))
			return
		}
		f.SetCellStyle(sheetName, cell, cell2, styleForH)

	}

	//вставить данные

	for idx, row := range lampOfNodeForExels {

		rowData := []interface{}{
			row.Id,
			row.LampID,
			row.Tabel,
			row.Name,
			row.NodeName,
			row.DateString,
			row.Service,
			row.PositionName,
		}

		cell, err := excelize.CoordinatesToCellName(1, idx+3)
		if err != nil {
			log.Error("Ошибка при преобразовании координат:", slog.String("error", err.Error()))
			return
		}
		cell2, err := excelize.CoordinatesToCellName(len(rowData), idx+3)
		if err != nil {
			log.Error("Ошибка при преобразовании координат:", slog.String("error", err.Error()))
			return
		}
		if err := f.SetSheetRow(sheetName, cell, &rowData); err != nil {
			log.Error("Ошибка при добавлении строки:", slog.String("error", err.Error()))
			return
		}
		f.SetCellStyle(sheetName, cell, cell2, styleForText)
	}

	prepareColomWith(f, sheetName, numCols)

	if err := f.SaveAs("Report" + "_nodeloc.xlsx"); err != nil {
		log.Error("Ошибка при сохранении файла", slog.String("error", err.Error()))
	}

}

// setColumnWidth устанавливает ширину столбца на листе.
func setColumnWidth(f *excelize.File, sheetName, colLetter string, width float64) {
	if err := f.SetColWidth(sheetName, colLetter, colLetter, width); err != nil {
		slog.Error("Ошибка при изменении ширины столбца", slog.String("error", err.Error()))
	}
}

func prepareColomWith(f *excelize.File, sheetName string, numCols int) {
	for col := 1; col <= numCols; col++ {
		colLetter, err := excelize.ColumnNumberToName(col)
		if err != nil {
			slog.Error("Ошибка при получении имени столбца", slog.String("error", err.Error()))
			continue
		}

		// Рассчитываем ширину столбца на основе содержимого
		maxWidth := 0
		for row := 1; row <= 4; row++ {
			cellValue, err := f.GetCellValue(sheetName, colLetter+strconv.Itoa(row))
			if err != nil {
				slog.Error("Ошибка при получении значения ячейки", slog.String("error", err.Error()))
				continue
			}
			cellLength := len([]rune(cellValue)) // Используем []rune для корректного подсчета символов Unicode
			if cellLength > maxWidth {
				maxWidth = cellLength
			}
		}

		// Устанавливаем ширину столбца, используя вынесенную функцию
		width := float64(maxWidth) + 4 // Добавляем небольшой отступ
		setColumnWidth(f, sheetName, colLetter, width)
	}
}

// createReportStyles задает стили для отчетов в формате Excel.
func createReportStyles(f *excelize.File) (int, int, error) {

	styleForText, err := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
		Font: &excelize.Font{
			Bold:   false,
			Color:  "000000",
			Italic: false,
			Family: "Time New Roman",
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})
	if err != nil {
		return styleForText, 0, err
	}

	styleForH, err := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
		Font: &excelize.Font{
			Bold:   true,
			Color:  "000000",
			Italic: true,
			Family: "Time New Roman",
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"999999"},
			Pattern: 1,
		},
	})

	if err != nil {
		return styleForText, styleForH, err
	}

	return styleForText, styleForH, nil
}
