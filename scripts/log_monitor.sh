#!/bin/bash 

logFile='/var/log/diskmonitor/monitor.log'
inotifywait -q -m $logFile -e modify |
     while read event_line ; do
	readlogfile $logFile -t CRITICAL  -l 1 | grep Line
	#echo "$event_line"
     done | 
     uniq
