package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /video/v1/playback-ids/{PLAYBACK_ID} */
public suspend fun PlaybackIDApi.getAssetOrLivestreamId(
    PLAYBACKID: String
): GetAssetOrLiveStreamIdResponse {
    return this.getAssetOrLivestreamId(PLAYBACKID = PLAYBACKID, options = RequestOptions())
}

/** GET /video/v1/playback-ids/{PLAYBACK_ID} */
public suspend fun PlaybackIDApi.getAssetOrLivestreamIdWithResponse(
    PLAYBACKID: String
): Pair<GetAssetOrLiveStreamIdResponse, Response> {
    return this.getAssetOrLivestreamIdWithResponse(PLAYBACKID = PLAYBACKID, options = RequestOptions())
}
