package main

import (
	"context"
	"cuncarancy/miner"
	"cuncarancy/postman"
	"time"
)

func main() {
	var coal int
	var mail []string

	minerContext, minerCancel := context.WithCancel(context.Background())
	postmanContext, postmanCancel := context.WithCancel(context.Background())

	go func() {
		time.Sleep(4 * time.Second)
		minerCancel()
	}()

	go func() {
		time.Sleep(4 * time.Second)
		postmanCancel()
	}()

	coalTransferPoint := miner.Сount_miner(minerContext, 2)
	mailTransferPoint := postman.Count_postman(postmanContext, 2)

	is_coal_closes := false
	is_mail_closes := false
	for !is_coal_closes || !is_mail_closes {
		select {
		case coals, ok := <-coalTransferPoint:
			if !ok {
				is_coal_closes = true
				continue
			}
			coal += coals

		case mails, ok := <-mailTransferPoint:
			if !ok {
				is_mail_closes = true
				continue
			}
			mail = append(mail, mails)
		}
	}

}
