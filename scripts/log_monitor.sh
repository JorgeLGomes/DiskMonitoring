#!/bin/bash 
# -----------------------------------------------------------------------------
# @file disk_monitor_alert.sh
# @brief Real-time disk monitoring alert script using inotifywait.
#
# This script continuously monitors the disk monitoring log file for modifications.
# When a change occurs, it uses the 'readlogfile' utility to check for
# CRITICAL level alerts logged within the last 1 minute are displayed.
#
# @author Jorge Gomes
# @date Created: November 13, 2025
# @version 1.0.0
#
# Change History:
# -----------------------------------------------------------------------------
# Date        | Version | Author       | Description
# -----------------------------------------------------------------------------
# 2025-11-13  | 1.0.0   | Jorge Gomes  | Initial creation using inotifywait and readlogfile.
# -----------------------------------------------------------------------------

logFile='/var/log/diskmonitor/monitor.log'
exeLogCheck='/usr/local/bin/logcheck'
inotifywait -q -m $logFile -e modify |
     while read event_line ; do
	${exeLogCheck} ${logFile} -t CRITICAL  -l 1 | grep Line
	#echo "$event_line"
     done | 
     uniq
