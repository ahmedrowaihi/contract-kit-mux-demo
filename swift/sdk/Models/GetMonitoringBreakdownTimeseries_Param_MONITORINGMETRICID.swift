import Foundation

public enum GetMonitoringBreakdownTimeseries_Param_MONITORINGMETRICID: String, Codable {
    case currentConcurrentViewers = "current-concurrent-viewers"
    case currentRebufferingPercentage = "current-rebuffering-percentage"
    case exitsBeforeVideoStart = "exits-before-video-start"
    case playbackFailurePercentage = "playback-failure-percentage"
    case currentAverageBitrate = "current-average-bitrate"
    case videoStartupFailurePercentage = "video-startup-failure-percentage"
}
