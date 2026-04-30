package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /{PLAYBACK_ID}/storyboard.{EXTENSION} */
public suspend fun StoryboardsApi.getImageStoryboard(
    PLAYBACKID: String,
    EXTENSION: GetImageStoryboard_Param_EXTENSION,
    TOKEN: String?,
    programStartTime: Int?,
    programEndTime: Int?,
    assetStartTime: Float?,
    assetEndTime: Float?
): ByteArray {
    return this.getImageStoryboard(PLAYBACKID = PLAYBACKID, EXTENSION = EXTENSION, TOKEN = TOKEN, programStartTime = programStartTime, programEndTime = programEndTime, assetStartTime = assetStartTime, assetEndTime = assetEndTime, options = RequestOptions())
}

/** GET /{PLAYBACK_ID}/storyboard.{EXTENSION} */
public suspend fun StoryboardsApi.getImageStoryboardWithResponse(
    PLAYBACKID: String,
    EXTENSION: GetImageStoryboard_Param_EXTENSION,
    TOKEN: String?,
    programStartTime: Int?,
    programEndTime: Int?,
    assetStartTime: Float?,
    assetEndTime: Float?
): Pair<ByteArray, Response> {
    return this.getImageStoryboardWithResponse(PLAYBACKID = PLAYBACKID, EXTENSION = EXTENSION, TOKEN = TOKEN, programStartTime = programStartTime, programEndTime = programEndTime, assetStartTime = assetStartTime, assetEndTime = assetEndTime, options = RequestOptions())
}

/** GET /{PLAYBACK_ID}/storyboard.vtt */
public suspend fun StoryboardsApi.getVttStoryboard(
    PLAYBACKID: String,
    TOKEN: String?,
    programStartTime: Int?,
    programEndTime: Int?,
    assetStartTime: Float?,
    assetEndTime: Float?
): String {
    return this.getVttStoryboard(PLAYBACKID = PLAYBACKID, TOKEN = TOKEN, programStartTime = programStartTime, programEndTime = programEndTime, assetStartTime = assetStartTime, assetEndTime = assetEndTime, options = RequestOptions())
}

/** GET /{PLAYBACK_ID}/storyboard.vtt */
public suspend fun StoryboardsApi.getVttStoryboardWithResponse(
    PLAYBACKID: String,
    TOKEN: String?,
    programStartTime: Int?,
    programEndTime: Int?,
    assetStartTime: Float?,
    assetEndTime: Float?
): Pair<String, Response> {
    return this.getVttStoryboardWithResponse(PLAYBACKID = PLAYBACKID, TOKEN = TOKEN, programStartTime = programStartTime, programEndTime = programEndTime, assetStartTime = assetStartTime, assetEndTime = assetEndTime, options = RequestOptions())
}

/** GET /{PLAYBACK_ID}/storyboard.json */
public suspend fun StoryboardsApi.getJsonStoryboard(
    PLAYBACKID: String,
    TOKEN: String?,
    programStartTime: Int?,
    programEndTime: Int?,
    assetStartTime: Float?,
    assetEndTime: Float?,
    format: GetJsonStoryboard_Param_Format?
): String {
    return this.getJsonStoryboard(PLAYBACKID = PLAYBACKID, TOKEN = TOKEN, programStartTime = programStartTime, programEndTime = programEndTime, assetStartTime = assetStartTime, assetEndTime = assetEndTime, format = format, options = RequestOptions())
}

/** GET /{PLAYBACK_ID}/storyboard.json */
public suspend fun StoryboardsApi.getJsonStoryboardWithResponse(
    PLAYBACKID: String,
    TOKEN: String?,
    programStartTime: Int?,
    programEndTime: Int?,
    assetStartTime: Float?,
    assetEndTime: Float?,
    format: GetJsonStoryboard_Param_Format?
): Pair<String, Response> {
    return this.getJsonStoryboardWithResponse(PLAYBACKID = PLAYBACKID, TOKEN = TOKEN, programStartTime = programStartTime, programEndTime = programEndTime, assetStartTime = assetStartTime, assetEndTime = assetEndTime, format = format, options = RequestOptions())
}
