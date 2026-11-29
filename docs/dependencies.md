```mermaid
flowchart TD
    CTL[control]
    SNK[sink]
    SRC[source]
    TFM[transform]
    WRK[worker]
    CON[contract]
    CFG[config]


    WRK --> CTL
    SRC & SNK & TFM --> WRK

    CON & CFG --> WRK & CTL & SRC & SNK & TFM
```