```mermaid
flowchart TD
    CTL[control]
    SNK[sink]
    SRC[source]
    TFM[transform]
    WRK[worker]


    WRK --> CTL
    SRC & SNK & TFM --> WRK

```