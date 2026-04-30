package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /data/v1/dimensions */
public suspend fun DimensionsApi.listDimensions(): ListDimensionsResponse {
    return this.listDimensions(options = RequestOptions())
}

/** GET /data/v1/dimensions */
public suspend fun DimensionsApi.listDimensionsWithResponse(): Pair<ListDimensionsResponse, Response> {
    return this.listDimensionsWithResponse(options = RequestOptions())
}

/** GET /data/v1/dimensions/{DIMENSION_ID} */
public suspend fun DimensionsApi.listDimensionValues(
    DIMENSIONID: String,
    limit: Int?,
    page: Int?,
    filters]: List<String>?,
    metricFilters]: List<String>?,
    timeframe]: List<String>?
): ListDimensionValuesResponse {
    return this.listDimensionValues(DIMENSIONID = DIMENSIONID, limit = limit, page = page, filters] = filters], metricFilters] = metricFilters], timeframe] = timeframe], options = RequestOptions())
}

/** GET /data/v1/dimensions/{DIMENSION_ID} */
public suspend fun DimensionsApi.listDimensionValuesWithResponse(
    DIMENSIONID: String,
    limit: Int?,
    page: Int?,
    filters]: List<String>?,
    metricFilters]: List<String>?,
    timeframe]: List<String>?
): Pair<ListDimensionValuesResponse, Response> {
    return this.listDimensionValuesWithResponse(DIMENSIONID = DIMENSIONID, limit = limit, page = page, filters] = filters], metricFilters] = metricFilters], timeframe] = timeframe], options = RequestOptions())
}

/** GET /data/v1/dimensions/{DIMENSION_ID}/elements */
public suspend fun DimensionsApi.listDimensionElements(
    DIMENSIONID: String,
    limit: Int?,
    page: Int?,
    filters]: List<String>?,
    metricFilters]: List<String>?,
    timeframe]: List<String>?,
    orderBy: ListDimensionElements_Param_OrderBy?,
    orderDirection: ListDimensionElements_Param_OrderDirection?
): ListDimensionValuesResponse {
    return this.listDimensionElements(DIMENSIONID = DIMENSIONID, limit = limit, page = page, filters] = filters], metricFilters] = metricFilters], timeframe] = timeframe], orderBy = orderBy, orderDirection = orderDirection, options = RequestOptions())
}

/** GET /data/v1/dimensions/{DIMENSION_ID}/elements */
public suspend fun DimensionsApi.listDimensionElementsWithResponse(
    DIMENSIONID: String,
    limit: Int?,
    page: Int?,
    filters]: List<String>?,
    metricFilters]: List<String>?,
    timeframe]: List<String>?,
    orderBy: ListDimensionElements_Param_OrderBy?,
    orderDirection: ListDimensionElements_Param_OrderDirection?
): Pair<ListDimensionValuesResponse, Response> {
    return this.listDimensionElementsWithResponse(DIMENSIONID = DIMENSIONID, limit = limit, page = page, filters] = filters], metricFilters] = metricFilters], timeframe] = timeframe], orderBy = orderBy, orderDirection = orderDirection, options = RequestOptions())
}
